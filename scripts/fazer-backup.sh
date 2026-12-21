#!/usr/bin/env bash
# Faz uma cópia do banco e confere se ela pode ser restaurada (pg_restore --list).
#
# Uso:  scripts/fazer-backup.sh
#       BACKUP_DIR=/media/pendrive/backups scripts/fazer-backup.sh   (outra pasta de destino)
#
# Usa o papel ijs_backup, que só lê. O arquivo sai em formato custom do pg_dump (compactado).
# O backup NÃO é criptografado: tem salários e feedbacks. Guarde como um documento de RH.
# Sai com código diferente de zero e mostra "BACKUP FALHOU" se algo der errado.
set -euo pipefail

cd "$(dirname "$0")/.."
export COMPOSE_FILE=${COMPOSE_FILE:-docker-compose.prod.yml}
BACKUP_DIR=${BACKUP_DIR:-backups}

fail() {
	echo >&2
	echo "############################################################" >&2
	echo "  BACKUP FALHOU: $1" >&2
	echo "  Nenhuma cópia nova foi gravada. Veja o erro acima." >&2
	echo "############################################################" >&2
	exit 1
}

umask 077
mkdir -p "$BACKUP_DIR" || fail "não consegui criar a pasta $BACKUP_DIR"
[ -w "$BACKUP_DIR" ] || fail "sem permissão de escrita em $BACKUP_DIR"

file="$BACKUP_DIR/ijs-$(date +%Y%m%d-%H%M%S).dump"
partial="$file.parcial"
trap 'rm -f "$partial"' EXIT

echo "Gerando a cópia do banco..."
# shellcheck disable=SC2016 # as variáveis são do container do banco
docker compose exec -T db sh -c 'pg_dump --username ijs_backup --dbname "$POSTGRES_DB" --format custom' \
	>"$partial" || fail "o pg_dump não terminou"
[ -s "$partial" ] || fail "a cópia saiu vazia"

echo "Conferindo a cópia (pg_restore --list)..."
list=$(docker compose exec -T db pg_restore --list <"$partial") || fail "a cópia não pode ser lida pelo pg_restore"
for table in users employees performance_reviews promotions audit_log goose_db_version; do
	grep -q "TABLE DATA public $table " <<<"$list" || fail "a cópia não tem os dados da tabela $table"
done

mv "$partial" "$file"
trap - EXIT
size=$(du -h "$file" | cut -f1)
total=$(find "$BACKUP_DIR" -maxdepth 1 -name 'ijs-*.dump' | wc -l)
echo
echo "Backup pronto: $file ($size). Cópias nesta pasta: $total."
echo "Copie para um pen drive ou outro disco: no mesmo disco, ele não protege de uma falha do disco."
