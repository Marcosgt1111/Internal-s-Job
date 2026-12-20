-- Promoções: só administradores chegam a estas consultas. Salários e justificativas saem daqui
-- apenas para eles.

-- name: GetPromotionSubject :one
-- Roda depois de LockEmployee, para ler o cargo que está valendo.
SELECT e.id, e.user_id, e.full_name, e.hire_date, u.is_active,
    t.name AS team_name, d.name AS department_name,
    p.id AS position_id, p.title, p.level, p.base_salary_cents, p.updated_at AS position_updated_at
FROM employees e
JOIN users u ON u.id = e.user_id
JOIN positions p ON p.id = e.position_id
LEFT JOIN teams t ON t.id = e.team_id
LEFT JOIN departments d ON d.id = t.department_id
WHERE e.id = $1;

-- name: ListPromotionPositions :many
SELECT id, title, level, base_salary_cents, updated_at
FROM positions
ORDER BY title COLLATE "pt-BR-x-icu", title, level;

-- name: LockPromotionPosition :one
-- Segura a remuneração até o fim do registro: uma alteração no mesmo instante espera.
SELECT id, title, level, base_salary_cents, updated_at FROM positions WHERE id = $1 FOR SHARE;

-- name: LockPromotionUser :one
SELECT is_active FROM users WHERE id = $1 FOR SHARE;

-- name: CreatePromotion :one
INSERT INTO promotions (
    employee_id, old_position_id, new_position_id, effective_date, justification,
    promoted_by_user_id, old_salary_cents, new_salary_cents
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
RETURNING id;

-- name: SetEmployeePosition :exec
UPDATE employees SET position_id = $2 WHERE id = $1;

-- name: ListPromotionRecords :many
-- Os dados de cada promoção que valem só para administradores. Sem nome, quem registrou aparece
-- como "Administração".
SELECT pr.id, pr.created_at, pr.old_salary_cents, pr.new_salary_cents,
    CASE WHEN pr.promoted_by_user_id IS NULL THEN ''
        ELSE COALESCE(e.full_name, NULLIF(u.name, ''), 'Administração') END::text AS promoted_by
FROM active_promotions pr
LEFT JOIN users u ON u.id = pr.promoted_by_user_id
LEFT JOIN employees e ON e.user_id = u.id
WHERE pr.employee_id = $1;

-- name: GetPromotionEmployeeID :one
SELECT employee_id FROM promotions WHERE id = $1;

-- name: GetLastPromotion :one
-- A promoção mais recente que vale. Roda depois de LockEmployee.
SELECT id, old_position_id, new_position_id, effective_date, created_at
FROM active_promotions
WHERE employee_id = $1
ORDER BY effective_date DESC, id DESC
LIMIT 1;

-- name: CreatePromotionCancellation :exec
INSERT INTO promotion_cancellations (promotion_id, cancelled_by_user_id, reason) VALUES ($1, $2, $3);
