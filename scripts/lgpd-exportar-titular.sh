#!/usr/bin/env bash
# Atende um pedido de acesso do titular (LGPD, art. 18): exporta em JSON os dados pessoais de uma pessoa.
#
# Uso:  scripts/lgpd-exportar-titular.sh pessoa@empresa.example admin@empresa.example
#       1º e-mail: o titular. 2º e-mail: o administrador que atende o pedido (fica na auditoria).
#
# Inclui: conta, cadastro, cargo e salário, feedbacks recebidos, promoções (com justificativa e
# anulações), sessões abertas e as ações que a própria pessoa fez no sistema (auditoria).
# Não inclui textos que a pessoa escreveu sobre outras pessoas.
#
# O arquivo sai em lgpd-exportacoes/ (fora do git). Entregue à pessoa e APAGUE a cópia depois.
# A exportação fica registrada na auditoria (ação lgpd_export), só com ids.
set -euo pipefail

cd "$(dirname "$0")/.."
export COMPOSE_FILE=${COMPOSE_FILE:-docker-compose.prod.yml}

subject=${1:-}
admin=${2:-}
if [ -z "$subject" ] || [ -z "$admin" ]; then
	echo "Uso: scripts/lgpd-exportar-titular.sh e-mail-do-titular e-mail-do-administrador" >&2
	exit 1
fi

umask 077
mkdir -p lgpd-exportacoes
out="lgpd-exportacoes/titular-$(date +%Y%m%d-%H%M%S).json"

# Uma transação: a exportação e o registro na auditoria acontecem juntos ou nenhum dos dois.
# shellcheck disable=SC2016 # as variáveis são do container do banco
docker compose exec -T db sh -c 'psql --username "$POSTGRES_USER" --dbname "$POSTGRES_DB" --no-psqlrc \
	--tuples-only --no-align --quiet -v ON_ERROR_STOP=1 -v subject="$0" -v admin="$1"' \
	"$(tr '[:upper:]' '[:lower:]' <<<"$subject")" "$(tr '[:upper:]' '[:lower:]' <<<"$admin")" >"$out" <<'SQL' || {
BEGIN;
SELECT id AS subject_id FROM users WHERE email = :'subject' \gset
SELECT id AS admin_id FROM users WHERE email = :'admin' AND role = 'admin' AND is_active \gset

INSERT INTO audit_log (actor_user_id, action, entity, entity_id)
VALUES (:admin_id, 'lgpd_export', 'user', :subject_id);

WITH e AS (SELECT * FROM employees WHERE user_id = :subject_id)
SELECT jsonb_pretty(jsonb_build_object(
    'geradoEm', now(),
    'controlador', 'Marking',
    'conta', (SELECT jsonb_build_object('email', u.email, 'nome', u.name, 'papel', u.role, 'ativa', u.is_active,
            'criadaEm', u.created_at, 'desativadaEm', u.deactivated_at, 'temSenha', u.password_hash IS NOT NULL)
        FROM users u WHERE u.id = :subject_id),
    'cadastro', (SELECT jsonb_build_object('nomeCompleto', e.full_name, 'admissao', e.hire_date,
            'areaDeEstudo', e.study_area, 'especializacao', e.specialization,
            'cargo', p.title, 'nivel', p.level, 'remuneracaoCentavos', p.base_salary_cents,
            'time', t.name, 'departamento', d.name,
            'liderDoTime', (SELECT l.full_name FROM employees l WHERE l.id = t.leader_id))
        FROM e JOIN positions p ON p.id = e.position_id
        LEFT JOIN teams t ON t.id = e.team_id LEFT JOIN departments d ON d.id = t.department_id),
    'feedbacksRecebidos', coalesce((SELECT jsonb_agg(jsonb_build_object('data', r.review_date, 'nota', r.score,
            'entregas', r.deliveries, 'pontosFortes', r.strengths, 'pontosAMelhorar', r.improvements,
            'registradoPor', coalesce(re.full_name, ru.name, ru.email)) ORDER BY r.review_date)
        FROM performance_reviews r JOIN e ON e.id = r.employee_id
        LEFT JOIN users ru ON ru.id = r.reviewer_user_id LEFT JOIN employees re ON re.user_id = ru.id), '[]'),
    'promocoes', coalesce((SELECT jsonb_agg(jsonb_build_object('vigencia', pr.effective_date,
            'cargoAnterior', o.title, 'nivelAnterior', o.level, 'cargoNovo', n.title, 'nivelNovo', n.level,
            'remuneracaoAnteriorCentavos', pr.old_salary_cents, 'remuneracaoNovaCentavos', pr.new_salary_cents,
            'justificativa', pr.justification, 'registradaEm', pr.created_at,
            'anulada', c.promotion_id IS NOT NULL, 'motivoDaAnulacao', c.reason) ORDER BY pr.effective_date)
        FROM promotions pr JOIN e ON e.id = pr.employee_id
        JOIN positions o ON o.id = pr.old_position_id JOIN positions n ON n.id = pr.new_position_id
        LEFT JOIN promotion_cancellations c ON c.promotion_id = pr.id), '[]'),
    'sessoesAbertas', coalesce((SELECT jsonb_agg(jsonb_build_object('inicio', s.created_at, 'ultimoUso', s.last_seen_at,
            'ip', s.ip, 'navegador', s.user_agent) ORDER BY s.created_at)
        FROM sessions s WHERE s.user_id = :subject_id), '[]'),
    'acoesNoSistema', coalesce((SELECT jsonb_agg(jsonb_build_object('quando', a.occurred_at, 'acao', a.action,
            'registro', a.entity, 'ip', a.ip) ORDER BY a.occurred_at)
        FROM audit_log a WHERE a.actor_user_id = :subject_id), '[]')
));
COMMIT;
SQL
	rm -f "$out"
	echo "Exportação cancelada. Confira se o 1º e-mail existe e se o 2º é de um administrador ativo." >&2
	exit 1
}

echo "Exportação pronta: $out"
echo "Entregue à pessoa por um meio seguro e apague este arquivo depois."
