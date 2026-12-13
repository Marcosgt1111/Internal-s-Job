-- name: GetLoginUser :one
SELECT id, password_hash, is_active FROM users WHERE email = $1;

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
    AND u.is_active;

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
-- details é opcional e nunca leva salário, e-mail nem textos pessoais: a aplicação não apaga a auditoria.
INSERT INTO audit_log (actor_user_id, action, entity, entity_id, ip, details)
VALUES (sqlc.narg(actor_user_id), @action, @entity, sqlc.narg(entity_id), sqlc.narg(ip),
    COALESCE(sqlc.narg(details)::jsonb, '{}'));

-- name: UpsertAdmin :one
INSERT INTO users (email, name, role, password_hash)
VALUES (@email, @name, 'admin', @password_hash::text)
ON CONFLICT (email) DO UPDATE SET
    name = EXCLUDED.name, role = 'admin', password_hash = EXCLUDED.password_hash, is_active = true
RETURNING id;

-- name: ListAccounts :many
SELECT u.id, u.email, u.role,
    COALESCE(e.full_name, NULLIF(u.name, ''), u.email)::text AS name,
    u.is_active,
    (u.password_hash IS NOT NULL)::boolean AS has_password,
    p.expires_at AS link_expires_at,
    ARRAY(SELECT t.name FROM teams t WHERE t.leader_id = e.id ORDER BY t.name)::text[] AS leads_teams
FROM users u
LEFT JOIN employees e ON e.user_id = u.id
LEFT JOIN password_links p ON p.user_id = u.id AND p.expires_at > now()
ORDER BY COALESCE(e.full_name, NULLIF(u.name, ''), u.email) COLLATE "pt-BR-x-icu", u.id;

-- name: GetAccountAccess :one
SELECT is_active, (password_hash IS NOT NULL)::boolean AS has_password
FROM users
WHERE id = $1;

-- name: SavePasswordLink :one
-- Troca o link anterior da pessoa, se houver.
INSERT INTO password_links (user_id, token_hash, expires_at)
VALUES (@user_id, @token_hash, now() + make_interval(secs => @max_age_seconds::int))
ON CONFLICT (user_id) DO UPDATE SET
    token_hash = EXCLUDED.token_hash, expires_at = EXCLUDED.expires_at
RETURNING expires_at;

-- name: GetPasswordLink :one
-- Só devolve links no prazo, de contas ainda ativas.
SELECT u.email, COALESCE(e.full_name, NULLIF(u.name, ''), u.email)::text AS name,
    (u.password_hash IS NOT NULL)::boolean AS has_password
FROM password_links p
JOIN users u ON u.id = p.user_id
LEFT JOIN employees e ON e.user_id = u.id
WHERE p.token_hash = $1
    AND p.expires_at > now()
    AND u.is_active;

-- name: UsePasswordLink :one
-- Apaga e devolve o dono na mesma instrução: de dois usos ao mesmo tempo, só um recebe a linha.
DELETE FROM password_links
WHERE token_hash = $1
    AND expires_at > now()
    AND EXISTS (SELECT 1 FROM users u WHERE u.id = password_links.user_id AND u.is_active)
RETURNING user_id;

-- name: DeletePasswordLink :exec
DELETE FROM password_links WHERE user_id = $1;

-- name: SetPassword :exec
UPDATE users SET password_hash = @password_hash::text WHERE id = @id;

-- name: ClearAccountLoginAttempts :exec
DELETE FROM login_attempts WHERE account_hash = $1;

-- name: LockActiveAdmins :many
-- Trava os administradores ativos até o fim da transação: duas desativações ao mesmo tempo
-- passam uma de cada vez, e a segunda já enxerga o resultado da primeira.
SELECT id FROM users
WHERE role = 'admin' AND is_active
ORDER BY id
FOR NO KEY UPDATE;

-- name: SetUserActive :execrows
-- Não conta nada quando a conta já estava assim.
UPDATE users SET is_active = @is_active WHERE id = @id AND is_active <> @is_active;

-- name: ReleaseTeamsLedByUser :many
UPDATE teams SET leader_id = NULL
WHERE leader_id = (SELECT e.id FROM employees e WHERE e.user_id = $1)
RETURNING id;
