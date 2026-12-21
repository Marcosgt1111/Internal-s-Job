#!/bin/sh
# Cria os papéis de operação, separados do ijs_app:
#   ijs_backup       lê todos os dados (pg_read_all_data) para o pg_dump; não grava nada.
#                    Não tem senha: só entra de dentro do container do banco (scripts/fazer-backup.sh).
#   ijs_maintenance  só lê as datas e apaga o que passou do prazo (serviço maintenance).
#
# O PostgreSQL roda este script sozinho só na primeira subida de um volume novo.
# Para um volume que já existe, rode uma vez (pode repetir sem problema):
#   docker compose -f docker-compose.prod.yml exec db sh /docker-entrypoint-initdb.d/03-create-ops-roles.sh
set -eu
# Sem exit: o entrypoint do PostgreSQL pode ler este arquivo com "." em vez de executá-lo.
create_ops_roles() {
	run_psql() {
		psql -v ON_ERROR_STOP=1 --no-psqlrc --quiet --username "$POSTGRES_USER" "$@"
	}

	run_psql --dbname "$POSTGRES_DB" -v password="$MAINTENANCE_DB_PASSWORD" <<'SQL'
SELECT 'CREATE ROLE ijs_backup' WHERE NOT EXISTS (SELECT FROM pg_roles WHERE rolname = 'ijs_backup') \gexec
ALTER ROLE ijs_backup WITH LOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE NOREPLICATION PASSWORD NULL;
GRANT pg_read_all_data TO ijs_backup;

SELECT 'CREATE ROLE ijs_maintenance' WHERE NOT EXISTS (SELECT FROM pg_roles WHERE rolname = 'ijs_maintenance') \gexec
ALTER ROLE ijs_maintenance WITH LOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE NOREPLICATION PASSWORD :'password';
SQL

	# Num volume novo as tabelas ainda não existem: a migração 00009 dá as permissões depois.
	# Num volume que já existe, as permissões vêm daqui.
	run_psql --dbname "$POSTGRES_DB" <<'SQL'
SELECT format('GRANT CONNECT ON DATABASE %I TO ijs_backup, ijs_maintenance', current_database()) \gexec
GRANT USAGE ON SCHEMA public TO ijs_maintenance;
SELECT stmt FROM (VALUES
    ('sessions', 'GRANT SELECT (expires_at, last_seen_at), DELETE ON sessions TO ijs_maintenance'),
    ('login_attempts', 'GRANT SELECT (attempted_at), DELETE ON login_attempts TO ijs_maintenance'),
    ('password_links', 'GRANT SELECT (expires_at), DELETE ON password_links TO ijs_maintenance'),
    ('audit_log', 'GRANT SELECT (occurred_at), DELETE ON audit_log TO ijs_maintenance')
) AS g(tbl, stmt)
WHERE to_regclass('public.' || tbl) IS NOT NULL \gexec
SQL
	echo "Papéis ijs_backup e ijs_maintenance prontos no banco $POSTGRES_DB."
}

# O docker-compose.yml de desenvolvimento não define a senha: lá os papéis de operação não são criados.
# No docker-compose.prod.yml ela é obrigatória.
if [ -z "${MAINTENANCE_DB_PASSWORD:-}" ]; then
	echo "MAINTENANCE_DB_PASSWORD vazia: papéis de operação não criados."
else
	create_ops_roles
fi
