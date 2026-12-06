#!/bin/sh
# Cria o usuário da aplicação (ijs_app): lê e grava dados, mas não cria nem apaga tabelas.
# As tabelas pertencem ao dono do banco (POSTGRES_USER), que só o serviço migrate usa.
#
# O PostgreSQL roda este script sozinho só na primeira subida de um volume novo.
# Para um volume que já existe, rode uma vez (pode repetir sem problema):
#   docker compose exec db sh /docker-entrypoint-initdb.d/02-create-app-role.sh
set -eu
: "${APP_DB_PASSWORD:?APP_DB_PASSWORD é obrigatória}"

run_psql() {
	psql -v ON_ERROR_STOP=1 --no-psqlrc --quiet --username "$POSTGRES_USER" "$@"
}

run_psql --dbname "$POSTGRES_DB" -v password="$APP_DB_PASSWORD" <<'SQL'
SELECT 'CREATE ROLE ijs_app' WHERE NOT EXISTS (SELECT FROM pg_roles WHERE rolname = 'ijs_app') \gexec
ALTER ROLE ijs_app WITH LOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE NOREPLICATION PASSWORD :'password';
SQL

# Banco principal e, se existir, o banco de testes.
for db in "$POSTGRES_DB" "${POSTGRES_DB}_test"; do
	exists=$(run_psql --dbname postgres --tuples-only --no-align -v db="$db" <<'SQL'
SELECT 1 FROM pg_database WHERE datname = :'db';
SQL
	)
	[ "$exists" = 1 ] || continue

	run_psql --dbname "$db" -v owner="$POSTGRES_USER" <<'SQL'
SELECT format('GRANT CONNECT ON DATABASE %I TO ijs_app', current_database()) \gexec
GRANT USAGE ON SCHEMA public TO ijs_app;
-- Tabelas criadas depois pelas migrações já nascem com acesso a dados, sem DDL.
-- Exceções (histórico de migrações e auditoria) ficam nas próprias migrações.
ALTER DEFAULT PRIVILEGES FOR ROLE :"owner" IN SCHEMA public
    GRANT SELECT, INSERT, UPDATE, DELETE ON TABLES TO ijs_app;
ALTER DEFAULT PRIVILEGES FOR ROLE :"owner" IN SCHEMA public
    GRANT USAGE, SELECT ON SEQUENCES TO ijs_app;
SQL
	echo "Usuário ijs_app pronto no banco $db."
done
