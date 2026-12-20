# Internal's Job Site

Plataforma interna de gestão de colaboradores, desempenho e promoções. O objetivo é ajudar a empresa a desenvolver e recolocar quem já trabalha nela.

## Stack

- Backend: Go 1.27, `net/http`, `pgx`, `sqlc` e `goose`
- Frontend: React, TypeScript e Vite
- Banco de dados: PostgreSQL 17
- Ambiente: Docker Compose

Não é preciso ter Go nem Node instalados: tudo roda em contêineres.

## Desenvolvimento

1. Copie `.env.example` para `.env` e troque as duas senhas, inclusive nas URLs que as repetem.
2. Suba os serviços. O serviço `migrate` aplica as migrações e termina antes de a API subir:

```bash
docker compose up --build
```

3. Em outro terminal, crie os dados fictícios. Eles incluem `admin@empresa.example`, um administrador sem cadastro de colaborador:

```bash
docker compose exec backend go run ./cmd/seed
```

4. Defina a senha desse administrador. O comando pede a senha no terminal, sem mostrá-la (12 caracteres ou mais):

```bash
docker compose exec backend go run ./cmd/create-admin -email admin@empresa.example -name "Marina Lopes"
```

Depois é só entrar em http://localhost:5173 com esse e-mail. Os colaboradores fictícios começam sem senha: gere o convite de cada um na tela **Acessos**.

| Serviço | Endereço |
|---|---|
| Frontend | http://localhost:5173 |
| API | http://localhost:8000/api/health |
| PostgreSQL | `localhost:5434` |

O backend não recarrega sozinho. Depois de mudar o código Go, rode `docker compose restart backend`.

### Usuários do banco

| Usuário | Quem usa | Pode |
|---|---|---|
| `POSTGRES_USER` (dono) | Serviço `migrate` e testes | Criar e alterar tabelas |
| `ijs_app` | API e seed | Ler e gravar dados. Não altera tabelas, a auditoria (`audit_log`) nem o histórico de migrações, não apaga feedbacks e não altera nem apaga promoções |

O `ijs_app` é criado por `docker/postgres/02-create-app-role.sh` na primeira subida do volume. Se o volume já existia antes desse script, rode uma vez:

```bash
docker compose exec db sh /docker-entrypoint-initdb.d/02-create-app-role.sh
```

## Testes e verificações

```bash
docker compose run --rm migrate go test ./...
docker compose exec frontend npm test
docker compose exec frontend npm run lint
docker run --rm -v "$PWD/backend:/src" -w /src golangci/golangci-lint:v2.15.0 golangci-lint run
docker run --rm -v "$PWD/backend:/src" -w /src sqlc/sqlc:1.31.1 generate
```

Os testes de integração usam o banco `internal_job_site_test`, criado na primeira vez que o volume do PostgreSQL sobe.

## Execução com imagens fechadas (Zorin OS)

1. Clone o repositório e crie o `.env` com `APP_ENV=production` e uma senha nova.
2. Suba os serviços:

```bash
docker compose -f docker-compose.prod.yml up -d --build
```

A aplicação fica em http://localhost:8080. O serviço `migrate` aplica as migrações antes de a API subir.

3. Crie o primeiro administrador:

```bash
docker compose -f docker-compose.prod.yml exec backend /app/create-admin -email pessoa@empresa.example -name "Nome da Pessoa"
```

As senhas perdidas são trocadas pela tela **Acessos**. Se o único administrador perder a dele, repita o comando com `-reset-password`. Isso encerra as sessões abertas da conta.

## Login e sessão

- A sessão dura até 8 horas e termina após 30 minutos sem uso. O banco guarda só o hash do token, e o cookie não é acessível por JavaScript.
- São aceitas 5 tentativas erradas por conta e endereço a cada 15 minutos. Há também limites por conta (20) e por endereço (50).
- O cookie exige HTTPS. Em `http://localhost` os navegadores abrem uma exceção; acessar por IP de outro computador só funciona com HTTPS.

## Convite e redefinição de senha

O sistema não envia e-mail. Na tela **Acessos**, o administrador gera um link e o entrega à pessoa, que cria a própria senha.

- O convite (conta sem senha) vale 3 dias, e a redefinição vale 24 horas. O link só serve uma vez e é gasto ao salvar a senha, não ao abrir.
- Cada pessoa tem um link por vez: gerar outro cancela o anterior.
- A senha antiga continua valendo até a nova ser salva. Salvar encerra as sessões abertas da conta.
- O administrador não gera link para a própria conta.
- O banco guarda só o hash do token. No endereço, o token vai depois do `#`, parte que o navegador não envia ao servidor.
- `audit_log` registra quem gerou cada link e quando a senha foi salva (`invite.created`, `password_reset.created` e `password.set`).

## Colaboradores e contas

- Só administradores cadastram, editam e desativam. A conta nova começa sem senha: o convite é gerado em **Acessos**.
- O líder vê as pessoas ativas dos times que lidera. Pessoas de outros times respondem 404, como se não existissem.
- Salário, e-mail e dados da conta só vão nas respostas para administradores. Para líderes, esses campos nem existem.
- O cargo pode ser corrigido até o primeiro feedback ou promoção. Depois disso, só muda por promoção.
- Desativar encerra as sessões, cancela o link de senha e deixa sem líder os times que a pessoa liderava. Reativar devolve o acesso com a senha anterior, mas não a liderança.
- Ninguém desativa a própria conta. Assim sempre resta um administrador ativo.
- `users.is_active` é a única marca de conta ativa.
- `audit_log` registra `employee.created`, `employee.updated`, `account.deactivated` e `account.reactivated`. Guarda nomes de campos e ids, nunca salário, e-mail ou textos pessoais.

## Feedbacks

- O líder avalia as pessoas ativas dos times que lidera. O administrador avalia quem está sem líder, sem time ou lidera o próprio time, e não avalia quem tem líder. Ninguém avalia a si mesmo.
- A nota é inteira, de 1 a 5. Entregas é obrigatório, e cada texto aceita até 4.000 caracteres.
- A data da conversa vai até hoje, é posterior ao último feedback e não é anterior à admissão nem a 6 meses atrás.
- Quem registrou pode corrigir por 24 horas, enquanto o feedback for o último da pessoa e ela continuar ao seu alcance. Ninguém apaga.
- As permissões são conferidas de novo ao salvar: a pessoa pode ter mudado de time com o formulário aberto.
- Se a sessão vencer com o formulário aberto, a tela pede a senha e salva sem perder o texto. Nada fica guardado no navegador.
- `audit_log` registra `review.created` e `review.updated`, com ids e nomes dos campos corrigidos, nunca a nota nem os textos. A versão anterior de um feedback corrigido não é guardada.

## Painel e Meu espaço

- O Painel conta só pessoas com conta ativa, sem quem está consultando. Administradores veem todas; líderes, as dos próprios times.
- “Prontos para subir” considera só o nível atual: média de 4,5 ou mais, pelo menos 2 feedbacks e 12 meses no nível. Os números ficam em `backend/internal/promotions/rules.go`. Especialistas não entram.
- Meu espaço responde com o cadastro da sessão e nunca recebe um id. É a única resposta fora da administração que traz salário, e só o da própria pessoa.
- A pessoa avaliada só vê a nota e os textos 24 horas depois do registro, quando a correção já não é possível. Isso vale também para líderes e administradores no próprio perfil e na própria média.
- A justificativa de uma promoção é da gestão: a própria pessoa não a vê em Meu espaço nem no próprio perfil.
- Consultas não entram na auditoria, só as mudanças.

## Organização

- Administradores e líderes veem a empresa toda: departamentos, times e quantidades. Só administradores recebem os nomes dos líderes e a remuneração, e só eles alteram os cadastros.
- As contagens incluem só contas ativas, inclusive a de quem consulta. O Painel não conta quem consulta: os totais podem diferir em uma pessoa.
- Qualquer pessoa com conta ativa pode liderar, mesmo de outro time, e mais de um time. Trocar o líder muda na hora quem vê e quem avalia.
- Só se exclui o que está vazio: departamento sem times, time sem ninguém (contas desativadas contam) e cargo que nunca foi usado, nem em promoção. O banco também recusa.
- Cargo e nível não são renomeados, porque fazem parte da trajetória das pessoas. A remuneração muda na hora para todos do cargo, e o valor anterior não é guardado no cargo (cada promoção guarda os valores da época).
- Nomes que só diferem por maiúsculas ou espaços são iguais (função `name_key` no banco). Acentos diferenciam. Caracteres invisíveis são recusados.
- Cada edição leva a versão que a pessoa abriu (`updatedAt`). Se outra já tiver salvado, a segunda é recusada com o código `stale`.
- `audit_log` registra `created`, `updated` e `deleted` de `department`, `team` e `position`, com ids e nomes de campos, nunca nomes nem valores de salário.

## Promoções

- Só administradores avaliam e registram promoções, na tela **Avaliar promoção** (`/colaboradores/:id/promocao`). Líderes e colaboradores recebem 403 na API e não veem o botão. Ninguém promove a si mesmo nem uma conta desativada.
- A tela compara o cargo atual com o proposto (nível, tempo no cargo, remuneração e diferença) e mostra as evidências do nível atual: nota média, tendência (última nota contra a média das anteriores, em até 5 feedbacks) e atrasos entre feedbacks.
- Valem o nível seguinte, no mesmo cargo ou em outro, pular nível (com aviso) e outro cargo no mesmo nível. Descer de nível ou reduzir a remuneração é recusado, também pelo banco.
- Não estar entre os "Prontos para subir" só gera aviso.
- A vigência vai de 30 dias atrás até hoje, depois da admissão e da última promoção. O cargo muda ao registrar. O feedback do dia da promoção conta no nível anterior, e a admissão não pode passar da primeira promoção.
- A justificativa é obrigatória e é lida pelo líder no perfil, mas não pela própria pessoa. Cada promoção guarda quem registrou e as remunerações da época, que só administradores veem.
- Uma promoção registrada por engano é anulada no perfil, com motivo: só a última, em até 30 dias. O cargo anterior volta, e o registro fica no banco, em `promotion_cancellations`. A visão `active_promotions` reúne as que valem.
- Se o cargo ou a remuneração mudarem com a tela aberta, o registro é recusado com o código `stale`. Dois registros ao mesmo tempo: o primeiro vale.
- `audit_log` registra `promotion.created` e `promotion.cancelled`, com ids, nunca salários, justificativa ou motivo. As promoções anteriores à migração 8 aparecem sem quem registrou e sem as remunerações.

## Estrutura

- `backend/cmd/api`: entrada da API
- `backend/cmd/migrate`: aplica as migrações com o usuário dono do banco
- `backend/cmd/create-admin`: cria o administrador ou redefine a senha dele
- `backend/cmd/seed`: dados fictícios de desenvolvimento
- `backend/db/migrations`: tabelas e restrições em SQL (goose)
- `backend/db/queries`: consultas usadas pelo sqlc
- `backend/internal/accounts`: login, sessões, links de senha, ativação de contas e quem está usando o sistema
- `backend/internal/dashboard`: totais, próximos feedbacks e prontos para subir do Painel
- `backend/internal/employees`: cadastro, lista e perfil dos colaboradores, e Meu espaço
- `backend/internal/organization`: departamentos, times, líderes e cargos
- `backend/internal/promotions`: avaliação, registro e anulação de promoções, e o critério de prontos para subir
- `backend/internal/reviews`: registro e correção de feedbacks, quem avalia quem e prazos de 6 meses
- `backend/internal/store`: código gerado pelo sqlc (não editar)
- `backend/internal/platform`: configuração, banco e HTTP
- `backend/tests/integration`: testes com PostgreSQL real
- `frontend`: interface React
- `.github/workflows/ci.yml`: lint, testes e build das imagens
