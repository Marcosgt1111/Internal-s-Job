# Inventário de dados pessoais (LGPD)

Controladora: **Marking**. Sistema interno, em um computador da empresa, sem acesso pela internet.
Encarregado: telefone **(00) 0000-0000** (provisório, substituir antes do uso).
Base legal principal: execução do contrato de trabalho e legítimo interesse na gestão de pessoas (art. 7º, V e IX).

Conferido contra o banco real (`information_schema.columns`) em 20/12/2026, com a migração 9. Ao criar uma coluna com dado pessoal, atualize esta tabela e o texto de `/privacidade` (`frontend/src/lib/privacy.ts`).

## Quem vê o quê

"Admin" = administrador. "Líder" = líder do time da pessoa. "Própria" = a própria pessoa, em Meu espaço ou no próprio perfil. A API confere a permissão em cada resposta; esconder na tela não basta.

| Tabela.coluna | Dado | Admin | Líder | Própria | Prazo de guarda |
|---|---|---|---|---|---|
| `users.email` | e-mail de acesso | sim | sim | sim | enquanto a conta existir |
| `users.name` | nome (admin sem cadastro) | sim | sim | sim | enquanto a conta existir |
| `users.password_hash` | senha cifrada (Argon2id) | não (ninguém lê) | não | não | trocada ao redefinir |
| `users.role`, `is_active`, `created_at`, `updated_at` | papel e situação da conta | sim | situação | sim | enquanto a conta existir |
| `users.deactivated_at` | data da desativação | sim (banco) | não | não | base do prazo de contas desativadas |
| `employees.full_name`, `hire_date`, `study_area`, `specialization` | cadastro | sim | sim | sim | 5 anos após a desativação* |
| `employees.team_id`, `position_id` | time e cargo | sim | sim | sim | 5 anos após a desativação* |
| `positions.base_salary_cents` | remuneração do cargo | sim | **não** | sim (Meu espaço) | sem prazo (dado do cargo) |
| `performance_reviews.score`, `deliveries`, `strengths`, `improvements`, `review_date` | feedback e nota | sim | sim | sim, após 24 h | 5 anos após a desativação* |
| `performance_reviews.reviewer_user_id` | quem registrou | sim | sim | sim | idem |
| `promotions.effective_date`, cargos | promoção | sim | sim | sim | 5 anos após a desativação* |
| `promotions.justification` | justificativa | sim | sim | **não** (só na exportação LGPD) | idem |
| `promotions.old_salary_cents`, `new_salary_cents`, `promoted_by_user_id` | remunerações da época e quem promoveu | sim | **não** | não | idem |
| `promotion_cancellations.reason`, `cancelled_by_user_id` | motivo da anulação | sim (banco) | não | não | idem |
| `teams.leader_id` | quem lidera | sim | sim (o próprio time) | sim | enquanto o time existir |
| `sessions.ip`, `user_agent`, horários | sessão aberta | não (banco) | não | não | apagada ao vencer (8 h, ou 30 min sem uso); limpeza diária |
| `login_attempts.account_hash`, `ip`, `attempted_at` | tentativa de login (e-mail só em hash) | não (banco) | não | não | 15 minutos; limpeza diária |
| `password_links.token_hash`, `expires_at` | link de senha (só o hash) | não (banco) | não | não | apagado ao usar ou vencer (3 dias ou 24 h); limpeza diária |
| `audit_log.actor_user_id`, `ip`, `action`, `entity`, `entity_id`, `details` | quem alterou o quê | não (banco) | não | não | **5 anos**; limpeza diária |

\* Prazo de 5 anos após a desativação: a data já fica em `users.deactivated_at`. A anonimização automática fica para depois do MVP; nenhuma conta chega ao prazo antes de 2031.

`audit_log` guarda só ids e nomes de campos, nunca salário, justificativa, motivo, e-mail ou textos pessoais. Leituras não são auditadas.

Tabelas sem dado pessoal: `departments`, `positions` (exceto a remuneração, que é do cargo e só vai para admin e para a própria pessoa), `goose_db_version`.

## Fora do banco

| Onde | O que tem | Cuidado |
|---|---|---|
| `backups/*.dump` e pen drive | cópia de todo o banco, **sem criptografia** | guardar como documento de RH; apagar cópias antigas |
| `lgpd-exportacoes/*.json` | dados de um titular | entregar e apagar |
| logs do Docker | IP de acesso no nginx; erros da API sem dados pessoais | rotação por serviço: até 5 arquivos de 10 MB; os mais antigos são apagados (semanas, conforme o uso) |
| `ca/ca.key` | chave da CA interna | pen drive guardado, nunca no servidor |

## Papéis do banco

| Papel | Pode |
|---|---|
| `ijs_app` (API) | ler e gravar dados; não altera tabelas nem a auditoria |
| `ijs_backup` | só ler, para o `pg_dump` |
| `ijs_maintenance` | ler as datas e apagar o que venceu; não lê dados pessoais |
| dono do banco | migrações, restauração e exportação LGPD |

## Pedido do titular

Prazo de resposta: 15 dias (art. 19, II). Registre a data do pedido.

1. **Confirme a identidade** de quem pede (pessoalmente ou pelo e-mail cadastrado).
2. **Acesso ou cópia:** no servidor, rode
   ```bash
   scripts/lgpd-exportar-titular.sh e-mail-do-titular e-mail-do-administrador
   ```
   O JSON sai em `lgpd-exportacoes/` com conta, cadastro, cargo e remuneração, feedbacks recebidos, promoções (com justificativa, remunerações e anulações), sessões abertas e as ações da pessoa no sistema. Não inclui textos que a pessoa escreveu sobre outras. A exportação fica na auditoria (`lgpd_export`, só ids). Entregue por um meio seguro e apague o arquivo.
3. **Correção:**
   - cadastro (nome, admissão, área, especialização, time, cargo antes do primeiro feedback ou promoção): pelo administrador, em **Colaboradores > Editar**;
   - feedback: só quem registrou corrige, em até 24 h. Depois disso, registre um novo feedback que esclareça, sem apagar o anterior;
   - promoção errada: anulação em até 30 dias, com motivo (tela do perfil). Depois disso, registre o caso fora do sistema e chame a equipe técnica.
4. **Exclusão:** feedbacks, promoções e auditoria não são apagados a pedido durante o prazo de guarda, porque fazem parte da relação de trabalho (art. 16, I). Desative a conta: o acesso termina na hora.
5. Responda ao titular por escrito e guarde a data da resposta.
