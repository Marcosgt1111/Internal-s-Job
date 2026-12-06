-- name: GetLatestReviewDate :one
SELECT review_date
FROM performance_reviews
WHERE employee_id = $1
ORDER BY review_date DESC
LIMIT 1;
