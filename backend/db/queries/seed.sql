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
INSERT INTO users (email)
VALUES ($1)
ON CONFLICT (email) DO UPDATE SET email = EXCLUDED.email
RETURNING id;

-- name: UpsertEmployee :one
INSERT INTO employees (user_id, team_id, position_id, full_name, hire_date, study_area, specialization)
VALUES ($1, $2, $3, $4, $5, $6, $7)
ON CONFLICT (user_id) DO UPDATE SET
    team_id = EXCLUDED.team_id,
    position_id = EXCLUDED.position_id,
    full_name = EXCLUDED.full_name,
    hire_date = EXCLUDED.hire_date,
    study_area = EXCLUDED.study_area,
    specialization = EXCLUDED.specialization
RETURNING id;

-- name: SetEmployeeManager :exec
UPDATE employees SET manager_id = $2 WHERE id = $1;

-- name: SetTeamLeaderByName :exec
UPDATE teams SET leader_id = $1 WHERE name = $2;

-- name: CountEmployeeReviews :one
SELECT count(*) FROM performance_reviews WHERE employee_id = $1;

-- name: CreateReview :exec
INSERT INTO performance_reviews (employee_id, reviewer_id, review_date, score, deliveries, strengths, improvements)
VALUES ($1, $2, $3, $4, $5, $6, $7);

-- name: CreatePromotionIfMissing :exec
INSERT INTO promotions (employee_id, old_position_id, new_position_id, effective_date, justification)
SELECT @employee_id::bigint, @old_position_id::bigint, @new_position_id::bigint,
    @effective_date::date, @justification::text
WHERE NOT EXISTS (
    SELECT 1 FROM promotions p
    WHERE p.employee_id = @employee_id::bigint AND p.new_position_id = @new_position_id::bigint
);
