-- +goose Up
-- Data da desativação da conta: base do prazo de guarda das contas desativadas (inventário LGPD).
-- Um gatilho mantém a data, para nenhum caminho de desativar ou reativar esquecer de gravá-la.
-- As contas já desativadas recebem a data desta migração.
ALTER TABLE users ADD COLUMN deactivated_at timestamptz;
UPDATE users SET deactivated_at = now() WHERE NOT is_active;
ALTER TABLE users ADD CONSTRAINT users_deactivated_at_matches_is_active
    CHECK (is_active = (deactivated_at IS NULL));

-- +goose StatementBegin
CREATE FUNCTION set_deactivated_at() RETURNS trigger
LANGUAGE plpgsql AS $$
BEGIN
    IF NEW.is_active THEN
        NEW.deactivated_at := NULL;
    ELSIF TG_OP = 'INSERT' OR OLD.is_active THEN
        NEW.deactivated_at := now();
    ELSE
        NEW.deactivated_at := OLD.deactivated_at;
    END IF;
    RETURN NEW;
END;
$$;
-- +goose StatementEnd

CREATE TRIGGER users_deactivated_at BEFORE INSERT OR UPDATE ON users
    FOR EACH ROW EXECUTE FUNCTION set_deactivated_at();

-- Limpeza por prazo: o papel ijs_maintenance (docker/postgres/03-create-ops-roles.sh) só lê as datas
-- e apaga linhas vencidas. Ele não lê nenhum dado pessoal e é o único que apaga a auditoria.
-- +goose StatementBegin
DO $$
BEGIN
    IF EXISTS (SELECT FROM pg_roles WHERE rolname = 'ijs_maintenance') THEN
        GRANT SELECT (expires_at, last_seen_at), DELETE ON sessions TO ijs_maintenance;
        GRANT SELECT (attempted_at), DELETE ON login_attempts TO ijs_maintenance;
        GRANT SELECT (expires_at), DELETE ON password_links TO ijs_maintenance;
        GRANT SELECT (occurred_at), DELETE ON audit_log TO ijs_maintenance;
    END IF;
END
$$;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DO $$
BEGIN
    IF EXISTS (SELECT FROM pg_roles WHERE rolname = 'ijs_maintenance') THEN
        REVOKE ALL ON sessions, login_attempts, password_links, audit_log FROM ijs_maintenance;
    END IF;
END
$$;
-- +goose StatementEnd
DROP TRIGGER users_deactivated_at ON users;
DROP FUNCTION set_deactivated_at();
ALTER TABLE users DROP COLUMN deactivated_at;
