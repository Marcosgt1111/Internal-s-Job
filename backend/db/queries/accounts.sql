-- name: GetLoginUser :one
SELECT u.id, u.password_hash, (u.is_active AND COALESCE(e.is_active, true))::boolean AS is_active
FROM users u
LEFT JOIN employees e ON e.user_id = u.id
WHERE u.email = $1;

-- name: CreateLoginAttempt :one
INSERT INTO login_attempts (account_hash, ip)
VALUES ($1, $2)
RETURNING id;

-- name: CountLoginAttempts :one
SELECT
    count(*) FILTER (WHERE account_hash = @account_hash AND ip IS NOT DISTINCT FROM sqlc.narg(ip)::inet) AS by_account_and_ip,
    count(*) FILTER (WHERE account_hash = @account_hash) AS by_account,
    count(*) FILTER (WHERE ip IS NOT DISTINCT FROM sqlc.narg(ip)::inet) AS by_ip
FROM login_attempts
WHERE attempted_at > now() - make_interval(secs => @window_seconds::int)
    AND (account_hash = @account_hash OR ip IS NOT DISTINCT FROM sqlc.narg(ip)::inet);

-- name: DeleteLoginAttempt :exec
DELETE FROM login_attempts WHERE id = $1;

-- name: ClearLoginAttempts :exec
DELETE FROM login_attempts
WHERE account_hash = @account_hash AND ip IS NOT DISTINCT FROM sqlc.narg(ip)::inet;

-- name: DeleteOldLoginAttempts :exec
DELETE FROM login_attempts
WHERE attempted_at <= now() - make_interval(secs => @window_seconds::int);

-- name: CreateSession :exec
INSERT INTO sessions (token_hash, user_id, expires_at, ip, user_agent)
VALUES (@token_hash, @user_id, now() + make_interval(secs => @max_age_seconds::int), sqlc.narg(ip), @user_agent);

-- name: GetSessionAccount :one
-- Só devolve sessões dentro dos dois prazos, de contas ainda ativas.
SELECT u.id AS user_id, u.email, u.role,
    COALESCE(e.full_name, NULLIF(u.name, ''), u.email)::text AS name,
    e.id AS employee_id,
    EXISTS (SELECT 1 FROM teams t WHERE t.leader_id = e.id)::boolean AS is_leader
FROM sessions s
JOIN users u ON u.id = s.user_id
LEFT JOIN employees e ON e.user_id = u.id
WHERE s.token_hash = @token_hash
    AND s.expires_at > now()
    AND s.last_seen_at > now() - make_interval(secs => @idle_seconds::int)
    AND u.is_active
    AND COALESCE(e.is_active, true);

-- name: TouchSession :exec
-- Grava no máximo uma vez por minuto, para não escrever no banco a cada requisição.
UPDATE sessions SET last_seen_at = now()
WHERE token_hash = $1 AND last_seen_at < now() - interval '1 minute';

-- name: DeleteSession :one
DELETE FROM sessions WHERE token_hash = $1 RETURNING user_id;

-- name: DeleteUserSessions :exec
DELETE FROM sessions WHERE user_id = $1;

-- name: DeleteExpiredSessions :exec
DELETE FROM sessions
WHERE expires_at <= now() OR last_seen_at <= now() - make_interval(secs => @idle_seconds::int);

-- name: CreateAuditEntry :exec
INSERT INTO audit_log (actor_user_id, action, entity, entity_id, ip)
VALUES (sqlc.narg(actor_user_id), @action, @entity, sqlc.narg(entity_id), sqlc.narg(ip));

-- name: UpsertAdmin :one
INSERT INTO users (email, name, role, password_hash)
VALUES (@email, @name, 'admin', @password_hash::text)
ON CONFLICT (email) DO UPDATE SET
    name = EXCLUDED.name, role = 'admin', password_hash = EXCLUDED.password_hash, is_active = true
RETURNING id;
