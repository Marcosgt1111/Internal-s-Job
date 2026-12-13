-- name: GetReviewSubject :one
-- Quem será avaliado, com o mesmo alcance das consultas de colaboradores. Roda depois de
-- LockEmployee, para ler o time que está valendo.
SELECT e.id, e.hire_date, u.is_active, t.leader_id
FROM employees e
JOIN users u ON u.id = e.user_id
LEFT JOIN teams t ON t.id = e.team_id
WHERE e.id = @id
    AND (@is_admin::boolean OR (u.is_active AND t.leader_id = @viewer_employee_id::bigint));

-- name: GetReviewedEmployeeID :one
SELECT employee_id FROM performance_reviews WHERE id = $1;

-- name: ListEmployeeReviews :many
-- Sem nome, quem avaliou aparece como "Administração": o e-mail não é mostrado a líderes.
SELECT r.id, r.review_date, r.score, r.deliveries, r.strengths, r.improvements,
    r.reviewer_user_id, r.created_at,
    COALESCE(e.full_name, NULLIF(u.name, ''), 'Administração')::text AS reviewer_name
FROM performance_reviews r
JOIN users u ON u.id = r.reviewer_user_id
LEFT JOIN employees e ON e.user_id = u.id
WHERE r.employee_id = $1
ORDER BY r.review_date DESC;

-- name: CreateReview :one
INSERT INTO performance_reviews (employee_id, reviewer_user_id, review_date, score, deliveries, strengths, improvements)
VALUES ($1, $2, $3, $4, $5, $6, $7)
RETURNING id;

-- name: UpdateReview :exec
UPDATE performance_reviews SET
    review_date = $2, score = $3, deliveries = $4, strengths = $5, improvements = $6
WHERE id = $1;
