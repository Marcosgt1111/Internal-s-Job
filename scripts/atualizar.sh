#!/usr/bin/env bash
# Atualiza o sistema no servidor: backup, código novo, imagens refeitas do zero e subida conferida.
#
# Uso:  scripts/atualizar.sh            (última versão da branch main)
#       scripts/atualizar.sh v1.1.0     (uma versão marcada com tag)
#
# Não pergunta nada no meio: o mesmo script pode ser chamado por uma esteira de CD no futuro.
# As migrações do banco rodam sozinhas na subida (serviço migrate), antes da API.
set -euo pipefail

cd "$(dirname "$0")/.."
export COMPOSE_FILE=${COMPOSE_FILE:-docker-compose.prod.yml}
target=${1:-main}

step() { printf '\n==> %s\n' "$1"; }

if [ -n "$(git status --porcelain --untracked-files=no)" ]; then
	echo "Há arquivos do projeto alterados neste computador. Atualização cancelada:" >&2
	git status --short --untracked-files=no >&2
	exit 1
fi
[ -s certs/servidor.crt ] && [ -s certs/servidor.key ] || {
	echo "Faltam certs/servidor.crt e certs/servidor.key. Rode scripts/gerar-certificados.sh." >&2
	exit 1
}
# Lê um valor do .env, sem aspas. Vazio se não houver.
env_value() { grep -E "^$1=" .env 2>/dev/null | tail -1 | cut -d= -f2- | tr -d "\"'" || true; }
public_url=$(env_value APP_PUBLIC_URL)
[ -n "$public_url" ] || {
	echo "Falta APP_PUBLIC_URL no .env (ex.: https://192.168.0.50). Veja o README." >&2
	exit 1
}
previous=$(git rev-parse --short HEAD)

step "1/5 Backup antes de atualizar"
if docker compose ps --status running --services | grep -qx db; then
	scripts/fazer-backup.sh
else
	echo "O banco não está rodando: primeira subida, sem backup."
fi

step "2/5 Código da versão $target"
git fetch --tags --prune origin
if git show-ref --verify --quiet "refs/tags/$target"; then
	git -c advice.detachedHead=false checkout "refs/tags/$target"
else
	git checkout "$target"
	git merge --ff-only "origin/$target"
fi
current=$(git rev-parse --short HEAD)
echo "Versão: $previous -> $current"

step "3/5 Imagens refeitas do zero (--pull --no-cache: traz as correções de segurança novas)"
docker compose build --pull --no-cache

step "4/5 Subindo (as migrações rodam antes da API)"
docker compose up -d --remove-orphans

step "5/5 Conferindo a API pelo endereço público ($public_url)"
# Pede o endereço público, com o certificado conferido para esse nome, mas conecta onde a porta
# realmente escuta (BIND_ADDRESS): com um IP da rede ali, localhost não atenderia.
bind=$(env_value BIND_ADDRESS)
[ -n "$bind" ] && [ "$bind" != 0.0.0.0 ] || bind=127.0.0.1
port=$(env_value HTTPS_PORT)
for _ in $(seq 1 30); do
	if curl -fsS --cacert certs/ca.crt --connect-to "::$bind:${port:-443}" "$public_url/api/health" >/dev/null 2>&1; then
		docker compose ps
		echo
		echo "Atualização concluída: versão $current no ar."
		exit 0
	fi
	sleep 2
done

docker compose ps
echo >&2
echo "A API não respondeu em 60 segundos. Veja: docker compose -f $COMPOSE_FILE logs --tail 100 migrate backend" >&2
echo "Para voltar à versão anterior: git checkout $previous && docker compose -f $COMPOSE_FILE up -d --build" >&2
echo "Se uma migração já tiver rodado, restaure o backup do passo 1 (README, Operação)." >&2
exit 1
