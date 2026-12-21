#!/usr/bin/env bash
# Restaura uma cópia feita por scripts/fazer-backup.sh.
#
# Teste (padrão): restaura num banco separado, compara as contagens com o banco em uso,
# confere uma promoção com justificativa e apaga o banco de teste no fim. Não mexe nos dados reais.
#   scripts/restaurar-backup.sh backups/ijs-20261220-020000.dump
#
# Produção: SUBSTITUI o banco em uso pela cópia. Antes, faz um backup do estado atual.
# Para a aplicação durante a troca e pede que se digite RESTAURAR para confirmar.
#   scripts/restaurar-backup.sh --producao backups/ijs-20261220-020000.dump
#
# Restaura com o dono do banco (POSTGRES_USER), nunca com o ijs_app.
set -euo pipefail

cd "$(dirname "$0")/.."
export COMPOSE_FILE=${COMPOSE_FILE:-docker-compose.prod.yml}

mode=teste
if [ "${1:-}" = --producao ]; then
	mode=producao
	shift
fi
file=${1:-}
if [ -z "$file" ] || [ ! -s "$file" ]; then
	echo "Informe o arquivo da cópia: scripts/restaurar-backup.sh [--producao] backups/ijs-....dump" >&2
	exit 1
fi

# psql e pg_restore rodam dentro do container do banco, como o dono do banco.
db_sh() {
	docker compose exec -T db sh -c "$1"
}
restore_into() { # $1: nome do banco de destino (criado vazio antes)
	# shellcheck disable=SC2016 # as variáveis são do container do banco
	db_sh 'dropdb --username "$POSTGRES_USER" --if-exists '"$1"' && createdb --username "$POSTGRES_USER" '"$1"
	# shellcheck disable=SC2016
	db_sh 'pg_restore --username "$POSTGRES_USER" --dbname '"$1"' --exit-on-error' <"$file"
}
counts() { # $1: banco. Uma linha "tabela quantidade" por tabela.
	# shellcheck disable=SC2016
	db_sh 'psql --username "$POSTGRES_USER" --dbname '"$1"' --no-psqlrc --tuples-only --no-align --field-separator " " -v ON_ERROR_STOP=1' <<-'SQL'
		SELECT format('SELECT %L, count(*) FROM %I;', tablename, tablename)
		FROM pg_tables WHERE schemaname = 'public' ORDER BY tablename \gexec
	SQL
}

if [ "$mode" = teste ]; then
	target=internal_job_site_restore
	echo "Restaurando $file no banco de teste $target..."
	restore_into "$target"

	# shellcheck disable=SC2016
	production=$(db_sh 'echo "$POSTGRES_DB"' | tr -d '\r')
	echo
	printf '%-28s %11s %10s\n' TABELA CÓPIA "EM USO" # Ó ocupa 2 bytes
	join <(counts "$target" | tr -d '\r' | sort) <(counts "$production" | tr -d '\r' | sort) |
		while read -r table restored current; do
			mark=""
			[ "$restored" = "$current" ] || mark="  (mudou desde a cópia)"
			printf '%-28s %10s %10s%s\n' "$table" "$restored" "$current" "$mark"
		done

	echo
	# Mostra só o id e o tamanho da justificativa: o texto não aparece no terminal.
	# shellcheck disable=SC2016
	db_sh 'psql --username "$POSTGRES_USER" --dbname '"$target"' --no-psqlrc --tuples-only --no-align' <<-'SQL'
		SELECT coalesce((
		    SELECT format('Promoção %s: justificativa com %s caracteres, de %s para %s.',
		        p.id, length(p.justification), o.title, n.title)
		    FROM promotions p JOIN positions o ON o.id = p.old_position_id JOIN positions n ON n.id = p.new_position_id
		    WHERE btrim(p.justification) <> '' ORDER BY p.id DESC LIMIT 1),
		    'Nenhuma promoção com justificativa nesta cópia.');
	SQL

	# shellcheck disable=SC2016
	db_sh 'dropdb --username "$POSTGRES_USER" '"$target"
	echo
	echo "Restauração de teste concluída. O banco $target foi apagado."
	exit 0
fi

echo "ATENÇÃO: isto SUBSTITUI todos os dados em uso pelos da cópia $file."
echo "O que foi registrado depois da cópia será perdido (um backup do estado atual é feito antes)."
read -r -p "Digite RESTAURAR para continuar: " answer
[ "$answer" = RESTAURAR ] || {
	echo "Cancelado."
	exit 1
}

scripts/fazer-backup.sh
echo "Parando a aplicação..."
docker compose stop frontend backend maintenance
# shellcheck disable=SC2016
production=$(db_sh 'echo "$POSTGRES_DB"' | tr -d '\r')
restore_into "$production"
# O pg_dump não leva as permissões do próprio banco: o banco recriado perde o GRANT CONNECT
# dos papéis (02 e 03 em docker/postgres). Refaz para os papéis que existem e confere cada um.
# shellcheck disable=SC2016
db_sh 'psql --username "$POSTGRES_USER" --dbname "$POSTGRES_DB" --no-psqlrc --tuples-only --no-align -v ON_ERROR_STOP=1' <<-'SQL'
	SELECT format('GRANT CONNECT ON DATABASE %I TO %I', current_database(), rolname)
	FROM pg_roles WHERE rolname IN ('ijs_app', 'ijs_backup', 'ijs_maintenance') \gexec
	SELECT format('%s: %s', rolname,
	    CASE WHEN has_database_privilege(rolname, current_database(), 'CONNECT') THEN 'conecta' ELSE 'SEM ACESSO' END)
	FROM pg_roles WHERE rolname IN ('ijs_app', 'ijs_backup', 'ijs_maintenance') ORDER BY rolname;
SQL
echo "Subindo a aplicação..."
docker compose up -d
echo "Banco restaurado a partir de $file. Confira o login e as telas principais."
echo "Confira também a limpeza: docker compose run --rm --no-deps maintenance -once"
