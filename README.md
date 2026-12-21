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
| `ijs_backup` | `scripts/fazer-backup.sh` (só produção) | Ler todos os dados (`pg_read_all_data`). Não grava nada e não tem senha: só entra de dentro do container do banco |
| `ijs_maintenance` | Serviço `maintenance` (só produção) | Ler as datas e apagar o que passou do prazo. Não lê dados pessoais |

O `ijs_app` é criado por `docker/postgres/02-create-app-role.sh` na primeira subida do volume. Se o volume já existia antes desse script, rode uma vez:

```bash
docker compose exec db sh /docker-entrypoint-initdb.d/02-create-app-role.sh
```

Os papéis `ijs_backup` e `ijs_maintenance` vêm de `docker/postgres/03-create-ops-roles.sh` e só existem em produção. Num volume de produção anterior à entrega 8, rode uma vez:

```bash
docker compose -f docker-compose.prod.yml exec db sh /docker-entrypoint-initdb.d/03-create-ops-roles.sh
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

Instalação no computador que serve o sistema na rede. Comandos no terminal, a partir da pasta do projeto. O roteiro de validação, com o que conferir em cada passo, está em [docs/guias/roteiro-zorin.md](docs/guias/roteiro-zorin.md).

1. Instale o Docker e o Git (só na primeira vez). Depois, saia e entre de novo na sessão do Linux:

```bash
sudo apt update
sudo apt install -y docker.io docker-compose-v2 git
sudo usermod -aG docker $USER
sudo systemctl enable docker   # o Docker sobe junto com a máquina
```

2. Baixe o projeto e crie o `.env` com três senhas aleatórias, sem mostrá-las na tela:

```bash
git clone https://github.com/Marcosgt1111/Internal-s-Job.git && cd Internal-s-Job
cp .env.example .env
P1=$(openssl rand -hex 24); P2=$(openssl rand -hex 24); P3=$(openssl rand -hex 24)
sed -i "s/troque-esta-senha-local/$P1/g; s/troque-esta-outra-senha/$P2/g; s/troque-esta-senha-de-manutencao/$P3/g; s/^APP_ENV=.*/APP_ENV=production/" .env
unset P1 P2 P3
```

Ainda no `.env`, ponha em `APP_PUBLIC_URL` o endereço que os outros computadores vão usar, com o IP desta máquina (`hostname -I` mostra): por exemplo `APP_PUBLIC_URL=https://192.168.0.50`. Os links de convite e de senha são montados com ele, e não com o endereço que o administrador está usando: assim, um convite gerado no próprio servidor (por `localhost`) também abre nos outros computadores. A API não sobe sem esse valor, nem com `localhost`, `http://` ou caminho no endereço.

3. Gere o certificado HTTPS. Sem argumento, o script usa o IP atual da máquina; para outro IP, informe-o (`scripts/gerar-certificados.sh 192.168.0.50`):

```bash
scripts/gerar-certificados.sh
```

Na primeira vez ele cria a CA interna em `ca/`. **Copie a pasta `ca/` para um pen drive guardado e apague `ca/ca.key` do computador**: quem tiver essa chave consegue emitir certificados que a rede aceita.

4. Suba os serviços. O `migrate` aplica as migrações antes de a API subir:

```bash
docker compose -f docker-compose.prod.yml up -d --build
docker compose -f docker-compose.prod.yml ps
```

5. Crie o primeiro administrador. O comando pede a senha no terminal, sem mostrá-la (12 caracteres ou mais):

```bash
docker compose -f docker-compose.prod.yml exec backend /app/create-admin -email pessoa@empresa.example -name "Nome da Pessoa"
```

6. Em cada computador que vai acessar o sistema, instale `certs/ca.crt` como autoridade confiável (uma vez só; veja "Confiar no certificado" abaixo). Depois, acesse `https://IP-DO-SERVIDOR`.

As senhas perdidas são trocadas pela tela **Acessos**. Se o único administrador perder a dele, repita o comando do passo 5 com `-reset-password`. Isso encerra as sessões abertas da conta.

| Serviço | Endereço |
|---|---|
| Sistema | `https://IP-DO-SERVIDOR` (porta 443) |
| HTTP | porta 80: só redireciona para HTTPS |
| API e banco | sem acesso pela rede |

As portas ficam no `.env` (`HTTP_PORT`, `HTTPS_PORT`). Com `BIND_ADDRESS=127.0.0.1`, o sistema só abre no próprio computador. Atenção: as portas publicadas pelo Docker não passam pelo firewall `ufw`.

Para o uso real, reserve o IP do servidor no roteador (reserva de DHCP pelo endereço MAC da placa de rede). Se o IP mudar, troque `APP_PUBLIC_URL` no `.env`, gere o certificado de novo (passo 3) e rode `docker compose -f docker-compose.prod.yml up -d`. Links gerados antes da troca apontam para o IP antigo: gere novos.

### Confiar no certificado

O certificado do servidor é assinado pela CA interna da Marking. Cada computador precisa confiar nela uma vez; depois disso, as renovações anuais não exigem nada nos computadores.

- **Windows (Edge e Chrome):** dê dois cliques em `ca.crt` > Instalar Certificado > Máquina Local > "Colocar todos os certificados no repositório a seguir" > **Autoridades de Certificação Raiz Confiáveis**.
- **Firefox:** em `about:config`, ative `security.enterprise_roots.enabled` (usa a lista do Windows) ou importe `ca.crt` em Configurações > Privacidade e Segurança > Certificados > Autoridades.
- **Linux (Zorin, Ubuntu):** `sudo cp ca.crt /usr/local/share/ca-certificates/marking-ca.crt && sudo update-ca-certificates`. O Chrome e o Firefox no Linux usam a própria lista: importe também em Configurações > Privacidade e segurança > Certificados > Autoridades.
- **Celular:** Android: Configurações > Segurança > Criptografia e credenciais > Instalar certificado > Certificado de CA. iPhone: abra o arquivo, instale o perfil e ative em Ajustes > Geral > Sobre > Ajustes de Confiança de Certificados.

Se o navegador mostrar "conexão não é particular", o computador ainda não confia na CA ou o endereço digitado não está no certificado. Não clique em "continuar mesmo assim".

## Login e sessão

- A sessão dura até 8 horas e termina após 30 minutos sem uso. O banco guarda só o hash do token, e o cookie não é acessível por JavaScript.
- São aceitas 5 tentativas erradas por conta e endereço a cada 15 minutos. Há também limites por conta (20) e por endereço (50).
- Os links de convite e de senha são montados pelo servidor com `APP_PUBLIC_URL`, nunca com o cabeçalho `Host` nem com o endereço da aba do administrador.
- O cookie exige HTTPS (`Secure`, prefixo `__Host-`). Em `http://localhost` os navegadores abrem uma exceção; por isso o desenvolvimento funciona sem certificado. Em produção, o nginx serve HTTPS (TLS 1.2 e 1.3), redireciona o HTTP e envia HSTS de 1 ano.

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

## Operação

Os comandos valem para o servidor, na pasta do projeto. Para encurtar, use `export COMPOSE_FILE=docker-compose.prod.yml`; os scripts já fazem isso sozinhos.

### Atualizar a versão

```bash
scripts/atualizar.sh          # última versão da main
scripts/atualizar.sh v1.1.0   # uma versão marcada com tag
```

O script faz um backup, baixa o código, refaz as imagens do zero (`--pull --no-cache`, que traz as correções de segurança novas), sobe os serviços e confere a API pelo HTTPS. Ele não pergunta nada no meio: no futuro, uma esteira de CD pode chamar o mesmo script. Sugestão: atualizar uma vez por mês e sempre que houver alerta de segurança. As atualizações do próprio Zorin ficam com o `unattended-upgrades`, que já vem ligado para correções de segurança.

### Rodar as migrações

As migrações rodam sozinhas a cada subida (serviço `migrate`), antes da API. Para rodar à mão e ver o resultado:

```bash
docker compose -f docker-compose.prod.yml run --rm migrate
```

Se uma migração falhar, a API não sobe. Veja o erro com `docker compose -f docker-compose.prod.yml logs migrate`.

### Fazer e restaurar backup

```bash
scripts/fazer-backup.sh                                            # cópia em backups/
BACKUP_DIR=/media/$USER/PENDRIVE/backups scripts/fazer-backup.sh   # direto no pen drive
```

Cada cópia é conferida com `pg_restore --list`. Se algo der errado, o script mostra **BACKUP FALHOU** e sai com erro, sem gravar a cópia. O backup ainda é manual: faça um por semana e antes de cada atualização, e guarde-o fora do servidor. **A cópia não é criptografada e tem salários**: trate o pen drive como um documento de RH.

Teste de restauração (não mexe nos dados em uso): restaura num banco separado, compara as contagens de cada tabela com o banco em uso, confere uma promoção com justificativa e apaga o banco de teste. Faça uma vez por mês:

```bash
scripts/restaurar-backup.sh backups/ijs-AAAAMMDD-HHMMSS.dump
```

Restaurar de verdade (substitui os dados em uso; faz antes um backup do estado atual e pede que se digite `RESTAURAR`):

```bash
scripts/restaurar-backup.sh --producao backups/ijs-AAAAMMDD-HHMMSS.dump
```

O banco é recriado. O script refaz a permissão de conexão dos papéis (que a cópia não leva) e mostra uma linha por papel: todas devem dizer `conecta`. Depois, confira o login e a limpeza (`docker compose -f docker-compose.prod.yml run --rm --no-deps maintenance -once`).

### Trocar o certificado

O certificado do servidor vale 397 dias. Para ver a validade:

```bash
openssl x509 -in certs/servidor.crt -noout -enddate
```

Para renovar (ou depois de mudar o IP), conecte o pen drive com a pasta da CA:

```bash
CA_DIR=/media/$USER/PENDRIVE/ca scripts/gerar-certificados.sh
docker compose -f docker-compose.prod.yml restart frontend
```

Os computadores não precisam de nada: a CA continua a mesma. A CA vale 10 anos; trocá-la exige instalar o `ca.crt` novo em todos os computadores.

### Consultar logs

```bash
docker compose -f docker-compose.prod.yml ps                       # estado de cada serviço
docker compose -f docker-compose.prod.yml logs --tail 100 backend  # API
docker compose -f docker-compose.prod.yml logs --tail 100 frontend # acessos e erros do nginx
docker compose -f docker-compose.prod.yml logs maintenance         # limpeza por prazo
docker compose -f docker-compose.prod.yml logs -f                  # tudo, ao vivo (Ctrl+C sai)
```

Os logs não trazem senhas, salários nem textos de feedback. Cada serviço guarda no máximo 5 arquivos de 10 MB (cerca de 50 MB): os mais antigos são apagados sozinhos, então o disco não enche e o IP de acesso registrado pelo nginx não fica guardado por tempo indeterminado.

### Reinício da máquina

Todos os serviços voltam sozinhos (`restart: unless-stopped`, Docker habilitado no boot). Se a API subir antes do banco, ela tenta de novo até conseguir. Um serviço parado de propósito com `docker compose stop` só volta com `docker compose -f docker-compose.prod.yml up -d`.

## Privacidade e LGPD

- O aviso de privacidade fica em `/privacidade`, aberto sem login, com link na Entrada e no rodapé do sistema. O texto está em `frontend/src/lib/privacy.ts`. **O telefone do encarregado é provisório**: troque antes do uso pela empresa.
- O inventário dos dados pessoais, quem vê cada um e por quanto tempo está em [docs/lgpd/inventario.md](docs/lgpd/inventario.md).
- Prazos aplicados pelo serviço `maintenance` (ao subir e todo dia às 03:00): sessões, tentativas de login e links de senha vencidos são apagados; a auditoria com mais de 5 anos é apagada. As contas desativadas guardam a data em `users.deactivated_at`; a anonimização após 5 anos fica para depois do MVP.
- Pedido de acesso do titular: `scripts/lgpd-exportar-titular.sh e-mail-do-titular e-mail-do-admin` gera um JSON em `lgpd-exportacoes/` e registra `lgpd_export` na auditoria. O procedimento completo, incluindo correção, está no inventário.

## Estrutura

- `backend/cmd/api`: entrada da API
- `backend/cmd/migrate`: aplica as migrações com o usuário dono do banco
- `backend/cmd/create-admin`: cria o administrador ou redefine a senha dele
- `backend/cmd/seed`: dados fictícios de desenvolvimento
- `backend/cmd/maintenance`: limpeza diária por prazo de guarda (LGPD)
- `backend/db/migrations`: tabelas e restrições em SQL (goose)
- `backend/db/queries`: consultas usadas pelo sqlc
- `backend/internal/accounts`: login, sessões, links de senha, ativação de contas e quem está usando o sistema
- `backend/internal/dashboard`: totais, próximos feedbacks e prontos para subir do Painel
- `backend/internal/employees`: cadastro, lista e perfil dos colaboradores, e Meu espaço
- `backend/internal/organization`: departamentos, times, líderes e cargos
- `backend/internal/maintenance`: o que é apagado e quando
- `backend/internal/promotions`: avaliação, registro e anulação de promoções, e o critério de prontos para subir
- `backend/internal/reviews`: registro e correção de feedbacks, quem avalia quem e prazos de 6 meses
- `backend/internal/store`: código gerado pelo sqlc (não editar)
- `backend/internal/platform`: configuração, banco e HTTP
- `backend/tests/integration`: testes com PostgreSQL real
- `frontend`: interface React. Em produção, o nginx serve HTTPS (`frontend/nginx.conf.template`)
- `scripts`: esteira (`security-check.sh`) e operação no servidor (certificados, backup, restauração, atualização, LGPD)
- `docker/postgres`: criação dos papéis do banco na primeira subida
- `docs/lgpd`: inventário de dados pessoais e procedimentos
- `docs/guias`: roteiro de instalação e validação no Zorin
- `.github/workflows/ci.yml`: lint, testes e build das imagens
