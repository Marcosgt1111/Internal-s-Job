-- +goose Up
-- Links de uso único para criar a senha: convite (conta sem senha) ou redefinição. O banco
-- guarda só o hash SHA-256 do token. Cada pessoa tem no máximo um link: gerar outro troca
-- este, e usar o link apaga a linha. O histórico fica em audit_log.
CREATE TABLE password_links (
    user_id bigint PRIMARY KEY REFERENCES users (id) ON DELETE CASCADE,
    token_hash bytea NOT NULL UNIQUE
        CONSTRAINT password_links_token_hash_is_sha256 CHECK (octet_length(token_hash) = 32),
    expires_at timestamptz NOT NULL
);

-- +goose StatementBegin
DO $$
BEGIN
    IF EXISTS (SELECT FROM pg_roles WHERE rolname = 'ijs_app') THEN
        GRANT SELECT, INSERT, UPDATE, DELETE ON password_links TO ijs_app;
    END IF;
END
$$;
-- +goose StatementEnd

-- +goose Down
DROP TABLE password_links;
