-- +goose Up
-- Nomes que só diferem por maiúsculas ou espaços são o mesmo nome. A ordenação ICU é citada para
-- "É" e "é" serem iguais em qualquer servidor. Acentos continuam diferenciando.
-- +goose StatementBegin
CREATE FUNCTION name_key(name text) RETURNS text
LANGUAGE sql IMMUTABLE STRICT PARALLEL SAFE
RETURN lower(btrim(regexp_replace(normalize(name, NFC), '\s+', ' ', 'g')) COLLATE "pt-BR-x-icu");
-- +goose StatementEnd

-- Se já houver nomes repetidos, a migração para aqui sem alterar nada: renomeie um deles e repita.
CREATE UNIQUE INDEX departments_name_key_idx ON departments (name_key(name));
CREATE UNIQUE INDEX teams_name_key_idx ON teams (department_id, name_key(name));
CREATE UNIQUE INDEX positions_title_key_idx ON positions (name_key(title), level);

-- Excluir um time deixava as pessoas dele sem time, sem avisar. Agora o banco recusa.
ALTER TABLE employees
    DROP CONSTRAINT employees_team_id_fkey,
    ADD CONSTRAINT employees_team_id_fkey FOREIGN KEY (team_id) REFERENCES teams (id) ON DELETE RESTRICT;

-- +goose Down
ALTER TABLE employees
    DROP CONSTRAINT employees_team_id_fkey,
    ADD CONSTRAINT employees_team_id_fkey FOREIGN KEY (team_id) REFERENCES teams (id) ON DELETE SET NULL;
DROP INDEX positions_title_key_idx;
DROP INDEX teams_name_key_idx;
DROP INDEX departments_name_key_idx;
DROP FUNCTION name_key(text);
