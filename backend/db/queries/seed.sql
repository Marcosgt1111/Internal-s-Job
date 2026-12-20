-- name: UpsertDepartment :one
INSERT INTO departments (name)
VALUES ($1)
ON CONFLICT (name) DO UPDATE SET name = EXCLUDED.name
RETURNING id;

-- name: UpsertTeam :one
INSERT INTO teams (department_id, name)
VALUES ($1, $2)
ON CONFLICT (department_id, name) DO UPDATE SET name = EXCLUDED.name
RETURNING id;

-- name: UpsertPosition :one
INSERT INTO positions (title, level, base_salary_cents)
VALUES ($1, $2, $3)
ON CONFLICT (title, level) DO UPDATE SET base_salary_cents = EXCLUDED.base_salary_cents
RETURNING id;

-- name: UpsertUser :one
INSERT INTO users (email, role, name)
VALUES ($1, $2, $3)
ON CONFLICT (email) DO UPDATE SET role = EXCLUDED.role, name = EXCLUDED.name
RETURNING id;

-- name: UpsertEmployee :one
-- O cargo não é regravado: depois de uma promoção, ele só muda por outra.
INSERT INTO employees (user_id, team_id, position_id, full_name, hire_date, study_area, specialization)
VALUES ($1, $2, $3, $4, $5, $6, $7)
ON CONFLICT (user_id) DO UPDATE SET
    team_id = EXCLUDED.team_id,
    full_name = EXCLUDED.full_name,
    hire_date = EXCLUDED.hire_date,
    study_area = EXCLUDED.study_area,
    specialization = EXCLUDED.specialization
RETURNING id;

-- name: SetTeamLeader :exec
UPDATE teams SET leader_id = $2 WHERE id = $1;

-- name: CountEmployeeReviews :one
SELECT count(*) FROM performance_reviews WHERE employee_id = $1;

-- name: CreatePastReview :exec
-- O registro leva a data da conversa: com a de hoje, Meu espaço esconderia o feedback por 24 horas.
INSERT INTO performance_reviews (
    employee_id, reviewer_user_id, review_date, score, deliveries, strengths, improvements, created_at
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $3::date);

-- name: CreatePromotionIfMissing :exec
INSERT INTO promotions (
    employee_id, old_position_id, new_position_id, effective_date, justification,
    promoted_by_user_id, old_salary_cents, new_salary_cents
)
SELECT @employee_id::bigint, o.id, n.id, @effective_date::date, @justification::text,
    @promoted_by_user_id::bigint, o.base_salary_cents, n.base_salary_cents
FROM positions o, positions n
WHERE o.id = @old_position_id::bigint AND n.id = @new_position_id::bigint
    AND NOT EXISTS (
        SELECT 1 FROM promotions p
        WHERE p.employee_id = @employee_id::bigint AND p.new_position_id = @new_position_id::bigint
    );
