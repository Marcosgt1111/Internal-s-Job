-- +goose Up
-- Nome de quem usa o sistema sem cadastro de colaborador (ex.: administrador do RH).
-- Quando há cadastro, vale employees.full_name.
ALTER TABLE users ADD COLUMN name text NOT NULL DEFAULT '';

-- Tentativas de login recentes, para limitar a adivinhação de senhas. Guarda o hash SHA-256
-- do e-mail digitado, não o texto: alguém pode digitar a senha no campo errado.
CREATE TABLE login_attempts (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    account_hash bytea NOT NULL
        CONSTRAINT login_attempts_account_hash_is_sha256 CHECK (octet_length(account_hash) = 32),
    ip inet,
    attempted_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX login_attempts_account_idx ON login_attempts (account_hash, attempted_at);
CREATE INDEX login_attempts_ip_idx ON login_attempts (ip, attempted_at);
CREATE INDEX login_attempts_attempted_at_idx ON login_attempts (attempted_at);

-- +goose StatementBegin
DO $$
BEGIN
    IF EXISTS (SELECT FROM pg_roles WHERE rolname = 'ijs_app') THEN
        GRANT SELECT, INSERT, UPDATE, DELETE ON login_attempts TO ijs_app;
        EXECUTE format('GRANT USAGE, SELECT ON SEQUENCE %s TO ijs_app',
            pg_get_serial_sequence('login_attempts', 'id'));
    END IF;
END
$$;
-- +goose StatementEnd

-- +goose Down
DROP TABLE login_attempts;
ALTER TABLE users DROP COLUMN name;
