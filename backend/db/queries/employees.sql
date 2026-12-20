-- Quem pode ver quem fica nestas consultas: o administrador vê todos e o líder, só as pessoas
-- ativas dos times que lidera. Sem is_admin e sem viewer_employee_id, nada é devolvido.

-- name: ListEmployees :many
-- A ordem em português põe Íris junto do I, e não depois do Z.
SELECT e.id, e.full_name, e.hire_date, e.study_area, u.is_active,
    p.title, p.level, t.name AS team_name, t.leader_id,
    r.last_review_date, (r.average_score IS NOT NULL)::boolean AS has_average,
    COALESCE(r.average_score, 0)::float8 AS average_score
FROM employees e
JOIN users u ON u.id = e.user_id
JOIN positions p ON p.id = e.position_id
LEFT JOIN teams t ON t.id = e.team_id
LEFT JOIN (
    -- A própria nota só entra na média depois do prazo de correção, como em Meu espaço.
    SELECT employee_id, max(review_date)::date AS last_review_date,
        avg(score) FILTER (
            WHERE employee_id <> @viewer_employee_id::bigint OR created_at <= @own_visible_until::timestamptz
        )::float8 AS average_score
    FROM performance_reviews
    GROUP BY employee_id
) r ON r.employee_id = e.id
WHERE @is_admin::boolean OR (u.is_active AND t.leader_id = @viewer_employee_id::bigint)
ORDER BY e.full_name COLLATE "pt-BR-x-icu", e.id;

-- name: GetEmployee :one
SELECT e.id, e.user_id, e.full_name, e.hire_date, e.study_area, e.specialization,
    e.team_id, e.position_id, u.email, u.is_active, (u.password_hash IS NOT NULL)::boolean AS has_password,
    p.title, p.level, t.name AS team_name, d.name AS department_name,
    l.id AS leader_id, l.full_name AS leader_name
FROM employees e
JOIN users u ON u.id = e.user_id
JOIN positions p ON p.id = e.position_id
LEFT JOIN teams t ON t.id = e.team_id
LEFT JOIN departments d ON d.id = t.department_id
LEFT JOIN employees l ON l.id = t.leader_id
WHERE e.id = @id
    AND (@is_admin::boolean OR (u.is_active AND t.leader_id = @viewer_employee_id::bigint));

-- name: GetOwnEmployee :one
-- Só para Meu espaço, sempre com o cadastro da sessão: não confere o alcance de quem consulta.
SELECT e.id, e.full_name, e.hire_date, p.title, p.level, t.name AS team_name,
    l.id AS leader_id, l.full_name AS leader_name
FROM employees e
JOIN positions p ON p.id = e.position_id
LEFT JOIN teams t ON t.id = e.team_id
LEFT JOIN employees l ON l.id = t.leader_id
WHERE e.id = $1;

-- name: GetEmployeeSalary :one
-- Só é chamada para administradores e para a própria pessoa, em Meu espaço: o salário não passa
-- pelas outras consultas.
SELECT p.base_salary_cents
FROM employees e
JOIN positions p ON p.id = e.position_id
WHERE e.id = $1;

-- name: ListEmployeePromotions :many
-- Só as promoções que valem, sem as anuladas.
SELECT pr.id, pr.effective_date, pr.justification,
    o.title AS old_title, o.level AS old_level, n.title AS new_title, n.level AS new_level
FROM active_promotions pr
JOIN positions o ON o.id = pr.old_position_id
JOIN positions n ON n.id = pr.new_position_id
WHERE pr.employee_id = $1
ORDER BY pr.effective_date DESC, pr.id DESC;

-- name: ListTeamsLedBy :many
SELECT id, name FROM teams WHERE leader_id = @employee_id::bigint ORDER BY name;

-- name: ListTeamOptions :many
SELECT t.id, t.name, d.name AS department_name
FROM teams t
JOIN departments d ON d.id = t.department_id
ORDER BY d.name, t.name;

-- name: ListPositionOptions :many
SELECT id, title, level FROM positions ORDER BY title, level;

-- name: CreateUser :one
-- Sem senha e sempre como colaborador: administradores só nascem pelo comando create-admin.
INSERT INTO users (email) VALUES ($1) RETURNING id;

-- name: CreateEmployee :one
INSERT INTO employees (user_id, team_id, position_id, full_name, hire_date, study_area, specialization)
VALUES ($1, $2, $3, $4, $5, $6, $7)
RETURNING id;

-- name: LockEmployee :one
SELECT e.user_id, e.team_id, e.position_id, e.full_name, e.hire_date, e.study_area, e.specialization, u.email
FROM employees e
JOIN users u ON u.id = e.user_id
WHERE e.id = $1
FOR UPDATE OF e;

-- name: HasCareerHistory :one
SELECT (
    EXISTS (SELECT 1 FROM performance_reviews r WHERE r.employee_id = @employee_id::bigint)
    OR EXISTS (SELECT 1 FROM active_promotions p WHERE p.employee_id = @employee_id::bigint)
)::boolean;

-- name: FirstPromotionDate :one
-- A admissão não pode passar da primeira promoção: a trajetória ficaria fora de ordem.
SELECT min(effective_date)::date FROM active_promotions WHERE employee_id = $1;

-- name: UpdateEmployee :exec
UPDATE employees SET
    team_id = $2, position_id = $3, full_name = $4, hire_date = $5, study_area = $6, specialization = $7
WHERE id = $1;

-- name: UpdateUserEmail :exec
UPDATE users SET email = $2 WHERE id = $1;

-- name: ReleaseTeamLeader :execrows
UPDATE teams SET leader_id = NULL WHERE id = @team_id AND leader_id = @employee_id::bigint;
