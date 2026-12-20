-- As contagens incluem só contas ativas.

-- name: ListDepartments :many
SELECT id, name, updated_at FROM departments ORDER BY name COLLATE "pt-BR-x-icu", id;

-- name: ListOrganizationTeams :many
SELECT t.id, t.department_id, t.name, t.leader_id, t.updated_at, l.full_name AS leader_name,
    (SELECT count(*) FROM employees e JOIN users u ON u.id = e.user_id
        WHERE e.team_id = t.id AND u.is_active) AS people
FROM teams t
LEFT JOIN employees l ON l.id = t.leader_id
ORDER BY t.name COLLATE "pt-BR-x-icu", t.id;

-- name: CountPeopleWithoutTeam :one
SELECT count(*) FROM employees e JOIN users u ON u.id = e.user_id
WHERE e.team_id IS NULL AND u.is_active;

-- name: ListPositionLevels :many
-- Sem o salário: esta consulta também responde a líderes.
SELECT p.id, p.title, p.level, p.updated_at,
    (SELECT count(*) FROM employees e JOIN users u ON u.id = e.user_id
        WHERE e.position_id = p.id AND u.is_active) AS people
FROM positions p
ORDER BY p.title COLLATE "pt-BR-x-icu", p.title, p.level;

-- name: ListPositionSalaries :many
-- Só é chamada para administradores.
SELECT id, base_salary_cents FROM positions;

-- name: CreateDepartment :one
INSERT INTO departments (name) VALUES ($1) RETURNING id;

-- name: GetDepartment :one
SELECT name, updated_at FROM departments WHERE id = $1;

-- name: UpdateDepartment :execrows
-- Nos três updates, updated_at é a versão que a pessoa viu: nada muda se outra já tiver salvado.
UPDATE departments SET name = @name WHERE id = @id AND updated_at = @seen_at;

-- name: DeleteDepartment :execrows
DELETE FROM departments WHERE id = $1;

-- name: CreateTeam :one
INSERT INTO teams (department_id, name, leader_id) VALUES ($1, $2, $3) RETURNING id;

-- name: GetTeam :one
SELECT department_id, name, leader_id, updated_at FROM teams WHERE id = $1;

-- name: UpdateTeam :execrows
UPDATE teams SET department_id = @department_id, name = @name, leader_id = sqlc.narg(leader_id)
WHERE id = @id AND updated_at = @seen_at;

-- name: DeleteTeam :execrows
DELETE FROM teams WHERE id = $1;

-- name: LockUserActive :one
-- Segura a conta até o fim da transação: uma desativação no mesmo instante espera e, depois,
-- encontra a liderança nova para retirar.
SELECT is_active FROM users WHERE id = $1 FOR SHARE;

-- name: LockPositions :exec
-- Um cadastro de cargo por vez, para dois níveis novos não nascerem com grafias diferentes.
LOCK TABLE positions IN SHARE ROW EXCLUSIVE MODE;

-- name: FindPositionTitle :one
-- A grafia já usada por outro nível do mesmo cargo.
SELECT title FROM positions WHERE name_key(title) = name_key(@title::text) ORDER BY id LIMIT 1;

-- name: CreatePosition :one
INSERT INTO positions (title, level, base_salary_cents) VALUES ($1, $2, $3) RETURNING id;

-- name: GetPosition :one
SELECT base_salary_cents, updated_at FROM positions WHERE id = $1;

-- name: UpdatePositionSalary :execrows
UPDATE positions SET base_salary_cents = @base_salary_cents WHERE id = @id AND updated_at = @seen_at;

-- name: DeletePosition :execrows
DELETE FROM positions WHERE id = $1;
