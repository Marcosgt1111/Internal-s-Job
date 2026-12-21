# Roteiro de validação no Zorin OS

Para executar no computador com Zorin (no teste: o seu PC em dual boot). Siga **só** o README; este roteiro diz o que conferir em cada passo. Marque cada item e anote o que fugir do esperado.

Você vai precisar de: internet, a sua senha do sudo, um pen drive e **um segundo aparelho na mesma rede** (notebook ou celular) para o acesso "de outro computador".

## 0. Antes de começar

| Passo | Conferir |
|---|---|
| Descubra o IP: `hostname -I` | Anote o primeiro número (ex.: `192.168.15.20`). É o endereço que os outros aparelhos vão usar. |
| No uso real (opcional no teste): reserve esse IP no roteador pelo MAC da placa (`ip link`) | No teste em dual boot não é preciso: se o IP mudar, gere o certificado de novo (passo 3). |

## 1. Docker e Git (README, passo 1)

| Passo | Conferir |
|---|---|
| Instalar e `sudo usermod -aG docker $USER` | Sem erros do `apt`. |
| Sair e entrar na sessão; `docker compose version` | Mostra a versão, sem "permission denied". |
| `systemctl is-enabled docker` | Responde `enabled`. Se não, `sudo systemctl enable docker`. |
| `systemctl is-active unattended-upgrades` | Responde `active` (atualizações de segurança do Zorin automáticas). |

## 2. Projeto e `.env` (README, passo 2)

| Passo | Conferir |
|---|---|
| `git clone` e os comandos do `.env` | Nenhuma senha aparece na tela. |
| `grep -c troque .env` | Responde `0` (todas as senhas foram trocadas). |
| `grep APP_ENV .env` | `APP_ENV=production`. |
| Edite `APP_PUBLIC_URL` no `.env` com o IP do passo 0 | `grep APP_PUBLIC_URL .env` mostra `https://SEU-IP` (sem barra no fim, sem localhost). |

## 3. Certificado (README, passo 3)

| Passo | Conferir |
|---|---|
| `scripts/gerar-certificados.sh` | Pede a senha do sudo uma vez; mostra o seu IP em "Subject Alternative Name" e a validade (cerca de 13 meses). |
| `ls -l certs` | `servidor.crt`, `servidor.key` e `ca.crt`. |
| Copie a pasta `ca/` para o pen drive; depois `rm ca/ca.key` | `ls ca` mostra só `ca.crt`. Guarde o pen drive. |

## 4. Subir do zero (README, passo 4)

| Passo | Conferir |
|---|---|
| `docker compose -f docker-compose.prod.yml up -d --build` | Termina sem erro (a primeira vez demora alguns minutos). |
| `docker compose -f docker-compose.prod.yml ps -a` | `db` healthy; `backend`, `frontend`, `maintenance` Up; `migrate` Exited (0). |
| `docker compose -f docker-compose.prod.yml logs db \| grep pront` | "Usuário ijs_app pronto" e "Papéis ijs_backup e ijs_maintenance prontos". |
| `docker compose -f docker-compose.prod.yml logs maintenance` | "limpeza por prazo concluída". |

## 5. Primeiro administrador (README, passo 5)

| Passo | Conferir |
|---|---|
| Comando `create-admin` com o seu e-mail | Pede a senha duas vezes, sem mostrá-la; termina com "Administrador pronto". |

## 6. Acesso no próprio Zorin

| Passo | Conferir |
|---|---|
| Instale a CA no Zorin e no navegador (README, "Confiar no certificado", Linux) | — |
| Abra `http://SEU-IP` | O endereço muda sozinho para `https://SEU-IP`, com cadeado, sem alerta. |
| Entre com o administrador | Abre o sistema. Crie um colaborador de teste e gere o convite em **Acessos**. |
| Confira o link do convite, gerado aqui no próprio servidor | Começa com `https://SEU-IP/senha#`, **não** com `localhost`. |
| No rodapé, clique em **Privacidade** | Abre o aviso da Marking com o telefone provisório. |

## 7. Acesso de outro aparelho da rede

| Passo | Conferir |
|---|---|
| Antes de instalar a CA, abra `https://SEU-IP` no outro aparelho | O navegador **recusa** com "conexão não é particular". É o esperado: o certificado não é confiável ainda. Não continue. |
| Instale `certs/ca.crt` no aparelho (copie por pen drive; README, "Confiar no certificado") | — |
| Abra `https://SEU-IP` de novo | Cadeado, sem alerta. Clique no cadeado: emitido por "Marking CA interna". |
| Entre com o administrador | Login funciona. Ferramentas do navegador (F12) > Aplicativo > Cookies: `__Host-ijs_session` com **Secure** e **HttpOnly** marcados. |
| Abra o link do convite do passo 6 neste aparelho e crie a senha | A pessoa de teste entra e vê Meu espaço. |

Se o outro aparelho não abrir nada (nem o alerta): confira se está na mesma rede e se o roteador não isola os aparelhos (rede de convidados).

## 8. Backup e restauração (README, "Fazer e restaurar backup")

| Passo | Conferir |
|---|---|
| `scripts/fazer-backup.sh` | "Backup pronto" com o tamanho do arquivo. |
| `scripts/restaurar-backup.sh backups/ijs-....dump` | Tabela com as contagens; CÓPIA igual a EM USO; no fim, "banco ... foi apagado". |
| Falha: `BACKUP_DIR=/root/x scripts/fazer-backup.sh` | Aparece **BACKUP FALHOU** e nenhuma cópia nova em `backups/`. |
| Copie o backup para o pen drive | O arquivo abre no pen drive (o tamanho bate). |

### 8.1 Restauração em produção (só no teste, nunca com dados reais)

Ensaia o caminho usado numa perda de dados. Faça com o sistema só com dados de teste.

| Passo | Conferir |
|---|---|
| `scripts/fazer-backup.sh` e anote o arquivo | "Backup pronto". |
| No sistema, crie uma área chamada "Depois do backup" | Aparece em **Organização**. |
| `scripts/restaurar-backup.sh --producao backups/ijs-....dump` e digite `RESTAURAR` | Faz outro backup antes, para a aplicação e mostra `ijs_app: conecta`, `ijs_backup: conecta`, `ijs_maintenance: conecta`. Nenhuma linha com **SEM ACESSO**. |
| Entre no sistema pelo outro aparelho | O login funciona. A área "Depois do backup" **sumiu** (o banco voltou ao estado da cópia). |
| `docker compose -f docker-compose.prod.yml run --rm --no-deps maintenance -once` | Termina com "limpeza por prazo concluída", sem erro de permissão. |
| `scripts/fazer-backup.sh` | "Backup pronto": o papel de backup acessa o banco restaurado. |

## 9. Reinício da máquina

| Passo | Conferir |
|---|---|
| Reinicie o Zorin (sem rodar nenhum comando depois) | — |
| Espere 1 minuto após o login e abra `https://SEU-IP` no outro aparelho | O sistema abre sem fazer nada no servidor. A sessão anterior pode pedir login de novo. |
| `docker compose -f docker-compose.prod.yml ps -a` | Os mesmos estados do passo 4. |

## 10. Atualização (README, "Atualizar a versão")

| Passo | Conferir |
|---|---|
| `scripts/atualizar.sh` | Faz o backup, refaz as imagens e termina com "Atualização concluída". Os dados continuam lá. |
| Ponha o IP da máquina em `BIND_ADDRESS` no `.env` e rode `scripts/atualizar.sh` de novo | Também termina com "Atualização concluída" (a conferência usa o `APP_PUBLIC_URL`, não `localhost`). Depois volte `BIND_ADDRESS` ao valor anterior, se quiser. |
| `docker inspect -f '{{.HostConfig.LogConfig}}' $(docker compose -f docker-compose.prod.yml ps -q frontend)` | Mostra `max-file:5 max-size:10m`: os logs têm rotação. |

## Resultado

Anote para a reunião sobre o Zorin definitivo: tempo da instalação, passos que geraram dúvida, se o IP mudou entre os testes e como foi instalar a CA em cada aparelho.
