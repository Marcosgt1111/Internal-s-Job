-- +goose Up

-- Hierarquia: o líder do time (teams.leader_id) é a única fonte de "quem lidera".
-- O gestor direto por colaborador saía do mesmo lugar e podia discordar do líder.
ALTER TABLE employees
    DROP CONSTRAINT employee_is_not_own_manager,
    DROP COLUMN manager_id;

-- Quem avalia é um usuário (líder do time ou admin), não um colaborador:
-- um admin sem cadastro de colaborador também pode avaliar.
ALTER TABLE performance_reviews
    ADD COLUMN reviewer_user_id bigint REFERENCES users (id) ON DELETE RESTRICT;
UPDATE performance_reviews r
SET reviewer_user_id = e.user_id
FROM employees e
WHERE e.id = r.reviewer_id;
ALTER TABLE performance_reviews
    ALTER COLUMN reviewer_user_id SET NOT NULL,
    DROP COLUMN reviewer_id,
    ADD CONSTRAINT performance_reviews_one_per_day UNIQUE (employee_id, review_date);
CREATE INDEX performance_reviews_reviewer_user_id_idx ON performance_reviews (reviewer_user_id);

-- Ninguém avalia a si mesmo. A regra cruza duas tabelas, por isso é um gatilho.
-- +goose StatementBegin
CREATE FUNCTION prevent_self_review() RETURNS trigger
LANGUAGE plpgsql AS $$
BEGIN
    IF EXISTS (
        SELECT 1 FROM employees WHERE id = NEW.employee_id AND user_id = NEW.reviewer_user_id
    ) THEN
        RAISE EXCEPTION 'colaborador não pode avaliar a si mesmo'
            USING ERRCODE = 'check_violation', CONSTRAINT = 'review_is_not_self_review';
    END IF;
    RETURN NEW;
END;
$$;
-- +goose StatementEnd

CREATE TRIGGER performance_reviews_prevent_self_review
    BEFORE INSERT OR UPDATE OF employee_id, reviewer_user_id ON performance_reviews
    FOR EACH ROW EXECUTE FUNCTION prevent_self_review();

-- Datas de criação e de última alteração.
ALTER TABLE users ADD COLUMN updated_at timestamptz NOT NULL DEFAULT now();
ALTER TABLE departments
    ADD COLUMN created_at timestamptz NOT NULL DEFAULT now(),
    ADD COLUMN updated_at timestamptz NOT NULL DEFAULT now();
ALTER TABLE positions
    ADD COLUMN created_at timestamptz NOT NULL DEFAULT now(),
    ADD COLUMN updated_at timestamptz NOT NULL DEFAULT now();
ALTER TABLE teams
    ADD COLUMN created_at timestamptz NOT NULL DEFAULT now(),
    ADD COLUMN updated_at timestamptz NOT NULL DEFAULT now();
ALTER TABLE employees
    ADD COLUMN created_at timestamptz NOT NULL DEFAULT now(),
    ADD COLUMN updated_at timestamptz NOT NULL DEFAULT now();
ALTER TABLE performance_reviews
    ADD COLUMN created_at timestamptz NOT NULL DEFAULT now(),
    ADD COLUMN updated_at timestamptz NOT NULL DEFAULT now();
-- Promoção é um registro histórico: não é alterada, só tem data de criação.
ALTER TABLE promotions ADD COLUMN created_at timestamptz NOT NULL DEFAULT now();

-- +goose StatementBegin
CREATE FUNCTION set_updated_at() RETURNS trigger
LANGUAGE plpgsql AS $$
BEGIN
    NEW.updated_at = now();
    RETURN NEW;
END;
$$;
-- +goose StatementEnd

CREATE TRIGGER users_set_updated_at BEFORE UPDATE ON users
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();
CREATE TRIGGER departments_set_updated_at BEFORE UPDATE ON departments
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();
CREATE TRIGGER positions_set_updated_at BEFORE UPDATE ON positions
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();
CREATE TRIGGER teams_set_updated_at BEFORE UPDATE ON teams
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();
CREATE TRIGGER employees_set_updated_at BEFORE UPDATE ON employees
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();
CREATE TRIGGER performance_reviews_set_updated_at BEFORE UPDATE ON performance_reviews
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();

-- Sessões do login. O banco guarda só o hash SHA-256 do token do cookie:
-- quem ler esta tabela não consegue usar as sessões.
CREATE TABLE sessions (
    token_hash bytea PRIMARY KEY
        CONSTRAINT sessions_token_hash_is_sha256 CHECK (octet_length(token_hash) = 32),
    user_id bigint NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    created_at timestamptz NOT NULL DEFAULT now(),
    last_seen_at timestamptz NOT NULL DEFAULT now(),
    expires_at timestamptz NOT NULL,
    ip inet,
    user_agent text NOT NULL DEFAULT '',
    CONSTRAINT sessions_expire_after_creation CHECK (expires_at > created_at)
);
CREATE INDEX sessions_user_id_idx ON sessions (user_id);
CREATE INDEX sessions_expires_at_idx ON sessions (expires_at);

-- Trilha de auditoria: a aplicação só insere, nunca altera nem apaga (permissões abaixo).
CREATE TABLE audit_log (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    occurred_at timestamptz NOT NULL DEFAULT now(),
    actor_user_id bigint REFERENCES users (id) ON DELETE RESTRICT,
    action text NOT NULL,
    entity text NOT NULL DEFAULT '',
    entity_id bigint,
    ip inet,
    details jsonb NOT NULL DEFAULT '{}'
);
CREATE INDEX audit_log_occurred_at_idx ON audit_log (occurred_at DESC);
CREATE INDEX audit_log_actor_idx ON audit_log (actor_user_id, occurred_at DESC);
CREATE INDEX audit_log_entity_idx ON audit_log (entity, entity_id);

-- Permissões do usuário da aplicação (ijs_app), criado por docker/postgres/02-create-app-role.sh.
-- Ele lê e grava dados, mas não altera o histórico de migrações nem a trilha de auditoria.
-- +goose StatementBegin
DO $$
BEGIN
    IF EXISTS (SELECT FROM pg_roles WHERE rolname = 'ijs_app') THEN
        GRANT SELECT, INSERT, UPDATE, DELETE ON ALL TABLES IN SCHEMA public TO ijs_app;
        GRANT USAGE, SELECT ON ALL SEQUENCES IN SCHEMA public TO ijs_app;
        REVOKE ALL ON goose_db_version FROM ijs_app;
        EXECUTE format('REVOKE ALL ON SEQUENCE %s FROM ijs_app',
            pg_get_serial_sequence('goose_db_version', 'id'));
        REVOKE UPDATE, DELETE, TRUNCATE ON audit_log FROM ijs_app;
    END IF;
END
$$;
-- +goose StatementEnd

-- +goose Down
DROP TABLE audit_log;
DROP TABLE sessions;

DROP FUNCTION set_updated_at() CASCADE;
ALTER TABLE promotions DROP COLUMN created_at;
ALTER TABLE performance_reviews DROP COLUMN created_at, DROP COLUMN updated_at;
ALTER TABLE employees DROP COLUMN created_at, DROP COLUMN updated_at;
ALTER TABLE teams DROP COLUMN created_at, DROP COLUMN updated_at;
ALTER TABLE positions DROP COLUMN created_at, DROP COLUMN updated_at;
ALTER TABLE departments DROP COLUMN created_at, DROP COLUMN updated_at;
ALTER TABLE users DROP COLUMN updated_at;

DROP TRIGGER performance_reviews_prevent_self_review ON performance_reviews;
DROP FUNCTION prevent_self_review();

-- Falha se houver avaliação feita por admin sem cadastro de colaborador: o modelo
-- antigo não tem como representá-la.
ALTER TABLE performance_reviews
    DROP CONSTRAINT performance_reviews_one_per_day,
    ADD COLUMN reviewer_id bigint REFERENCES employees (id) ON DELETE RESTRICT;
UPDATE performance_reviews r
SET reviewer_id = e.id
FROM employees e
WHERE e.user_id = r.reviewer_user_id;
ALTER TABLE performance_reviews
    ALTER COLUMN reviewer_id SET NOT NULL,
    DROP COLUMN reviewer_user_id;
CREATE INDEX performance_reviews_reviewer_id_idx ON performance_reviews (reviewer_id);

ALTER TABLE employees
    ADD COLUMN manager_id bigint REFERENCES employees (id) ON DELETE SET NULL,
    ADD CONSTRAINT employee_is_not_own_manager CHECK (manager_id IS DISTINCT FROM id);
CREATE INDEX employees_manager_id_idx ON employees (manager_id);
