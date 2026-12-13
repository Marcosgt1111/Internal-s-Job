-- +goose Up
-- Uma marca só de conta ativa: users.is_active. Com duas, reativar a conta sem reativar o
-- cadastro deixava a pessoa sem conseguir entrar. Quem estava desligado continua desativado.
UPDATE users u SET is_active = false
FROM employees e
WHERE e.user_id = u.id AND NOT e.is_active AND u.is_active;
ALTER TABLE employees DROP COLUMN is_active;

-- +goose Down
ALTER TABLE employees ADD COLUMN is_active boolean NOT NULL DEFAULT true;
