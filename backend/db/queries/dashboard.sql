-- name: ListDashboardPeople :many
-- Mesmo alcance das consultas de colaboradores, só com contas ativas e sem quem consulta: a
-- situação dessa pessoa está em Meu espaço. Mudar de cargo sem mudar de nível não recomeça a
-- contagem do tempo no nível. O feedback do dia da promoção conta no nível anterior.
SELECT e.id, e.full_name, e.hire_date, p.title, p.level, t.name AS team_name, t.department_id,
    t.leader_id, l.full_name AS leader_name, COALESCE(lv.changed_on, e.hire_date)::date AS level_since,
    (SELECT max(r.review_date) FROM performance_reviews r WHERE r.employee_id = e.id)::date AS last_review_date,
    lr.review_count AS level_review_count, lr.average_score::float8 AS level_average_score
FROM employees e
JOIN users u ON u.id = e.user_id
JOIN positions p ON p.id = e.position_id
LEFT JOIN teams t ON t.id = e.team_id
LEFT JOIN employees l ON l.id = t.leader_id
CROSS JOIN LATERAL (
    SELECT max(pr.effective_date) AS changed_on
    FROM active_promotions pr
    JOIN positions o ON o.id = pr.old_position_id
    JOIN positions n ON n.id = pr.new_position_id
    WHERE pr.employee_id = e.id AND o.level <> n.level
) lv
CROSS JOIN LATERAL (
    SELECT count(*) AS review_count, COALESCE(avg(r.score), 0) AS average_score
    FROM performance_reviews r
    WHERE r.employee_id = e.id
        AND r.review_date >= COALESCE(lv.changed_on + 1, e.hire_date)
) lr
WHERE u.is_active AND e.id <> @viewer_employee_id::bigint
    AND (@is_admin::boolean OR t.leader_id = @viewer_employee_id::bigint)
ORDER BY e.full_name COLLATE "pt-BR-x-icu", e.id;
