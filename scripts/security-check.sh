#!/usr/bin/env bash
# Esteira de qualidade e segurança. Roda igual localmente e no CI:
#   docker compose --profile security run --rm security
#
# Política equilibrada: bloqueia segredos, falhas no nosso código, testes quebrados
# e vulnerabilidades HIGH/CRITICAL que já têm correção. O resto vai para os relatórios.
set -uo pipefail

cd /src
REPORTS=reports
mkdir -p "$REPORTS"
FAILED=()

step() { printf '\n\033[1m==> %s\033[0m\n' "$1"; }

check() {
	local name=$1
	shift
	if "$@"; then
		printf '\033[32mOK\033[0m %s\n' "$name"
	else
		printf '\033[31mFALHOU\033[0m %s\n' "$name"
		FAILED+=("$name")
		return 1
	fi
}

TRIVY_BLOCK=(--severity HIGH,CRITICAL --ignore-unfixed --ignorefile .trivyignore.yaml --exit-code 1)

step "1/8 Segredos (Gitleaks)"
check ".env fora do Git" bash -c '! git ls-files --error-unmatch .env >/dev/null 2>&1'
check "segredos no código" gitleaks dir . --config .gitleaks.toml --redact --no-banner \
	--report-format sarif --report-path "$REPORTS/gitleaks.sarif"

step "2/8 Código gerado pelo sqlc em dia"
check "sqlc diff" bash -c 'cd backend && sqlc diff'

step "3/8 Lint e SAST do Go (golangci-lint com gosec)"
check "golangci-lint" bash -c 'cd backend && golangci-lint run ./...'

step "4/8 Testes do Go, com PostgreSQL real"
check "go test" bash -c "cd backend && go test -race -count=1 -coverprofile=../$REPORTS/go-coverage.out ./..."

step "5/8 Frontend: lint, testes e build"
check "npm ci" bash -c 'cd frontend && npm ci --no-audit --no-fund --loglevel=error'
check "oxlint" bash -c 'cd frontend && npm run lint --silent'
check "vitest" bash -c 'cd frontend && npm run test:coverage --silent'
check "build" bash -c 'cd frontend && npm run build --silent'

step "6/8 Vulnerabilidades alcançáveis no Go (govulncheck)"
check "govulncheck" bash -c 'cd backend && govulncheck ./...'

step "7/8 Dependências e configuração (Trivy)"
trivy fs --quiet --scanners vuln,misconfig --skip-dirs frontend/node_modules --skip-dirs "$REPORTS" \
	--format json --output "$REPORTS/trivy-fs.json" . || true
check "trivy fs" trivy fs --quiet --scanners vuln,misconfig \
	--skip-dirs frontend/node_modules --skip-dirs "$REPORTS" "${TRIVY_BLOCK[@]}" .

step "8/8 Imagens de execução (build, Trivy e SBOM)"
# --pull e --no-cache: sempre a imagem base mais nova e o "apk upgrade" rodando de novo. Com cache,
# o Trivy acusava correções já publicadas que a camada antiga não tinha.
if check "build das imagens" docker compose -f docker-compose.prod.yml build --quiet --pull --no-cache; then
	for service in backend frontend; do
		image="internal-job-site-$service"
		trivy image --quiet --format json --output "$REPORTS/trivy-image-$service.json" "$image" || true
		trivy image --quiet --format cyclonedx --output "$REPORTS/sbom-$service.cdx.json" "$image" || true
		check "trivy image $service" trivy image --quiet "${TRIVY_BLOCK[@]}" "$image"
	done
fi

printf '\n'
if ((${#FAILED[@]})); then
	printf '\033[31mEsteira falhou em %d verificação(ões):\033[0m\n' "${#FAILED[@]}"
	printf '  - %s\n' "${FAILED[@]}"
	printf 'Relatórios em %s/\n' "$REPORTS"
	exit 1
fi
printf '\033[32mEsteira aprovada.\033[0m Relatórios em %s/\n' "$REPORTS"
