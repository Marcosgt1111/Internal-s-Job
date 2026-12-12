# Ferramentas da esteira de qualidade e segurança.
# Versões e checksums fixos: atualize os dois juntos, conferindo a release oficial.
FROM node:24-slim AS node
FROM docker:28-cli AS docker

FROM golang:1.27.5
ARG TARGETARCH

ARG TRIVY_VERSION=0.76.2
ARG TRIVY_SHA256_AMD64=bc0fc726e017b8927a62b2d3531d7a84ee01769daf5c99ed866dced54089fdbf
ARG TRIVY_SHA256_ARM64=ab9d51f86e6a5fb936f605faff6b593ac51bc378fff4d3e8b9d58358b9c367c3
ARG GITLEAKS_VERSION=8.30.1
ARG GITLEAKS_SHA256_AMD64=551f6fc83ea457d62a0d98237cbad105af8d557003051f41f3e7ca7b3f2470eb
ARG GITLEAKS_SHA256_ARM64=e4a487ee7ccd7d3a7f7ec08657610aa3606637dab924210b3aee62570fb4b080
ARG SQLC_VERSION=1.31.1
ARG SQLC_SHA256_AMD64=497ae4fcdfa64c5b0c311ffe4c2bd991e43991e82e5367792ed78bc2dca27354
ARG SQLC_SHA256_ARM64=b7cae247740d0c51a1e657479e5b2d21e6fef428f596682a01bc55bf4ab8a23d
ARG GOLANGCI_LINT_VERSION=v2.15.0
ARG GOVULNCHECK_VERSION=v1.10.0

# Node para o frontend e o cliente do Docker para construir e analisar as imagens.
COPY --from=node /usr/local/bin/node /usr/local/bin/node
COPY --from=node /usr/local/lib/node_modules /usr/local/lib/node_modules
RUN ln -s /usr/local/lib/node_modules/npm/bin/npm-cli.js /usr/local/bin/npm \
    && ln -s /usr/local/lib/node_modules/npm/bin/npx-cli.js /usr/local/bin/npx
COPY --from=docker /usr/local/bin/docker /usr/local/bin/docker
COPY --from=docker /usr/local/libexec/docker/cli-plugins/docker-compose /usr/local/libexec/docker/cli-plugins/docker-compose
COPY --from=docker /usr/local/libexec/docker/cli-plugins/docker-buildx /usr/local/libexec/docker/cli-plugins/docker-buildx

# Binários baixados das releases oficiais, conferidos pelo SHA-256 antes de instalar.
RUN set -eu; \
    case "$TARGETARCH" in \
      amd64) trivy_arch=Linux-64bit; trivy_sum=$TRIVY_SHA256_AMD64; \
             gitleaks_arch=x64; gitleaks_sum=$GITLEAKS_SHA256_AMD64; \
             sqlc_arch=amd64; sqlc_sum=$SQLC_SHA256_AMD64 ;; \
      arm64) trivy_arch=Linux-ARM64; trivy_sum=$TRIVY_SHA256_ARM64; \
             gitleaks_arch=arm64; gitleaks_sum=$GITLEAKS_SHA256_ARM64; \
             sqlc_arch=arm64; sqlc_sum=$SQLC_SHA256_ARM64 ;; \
      *) echo "arquitetura não suportada: $TARGETARCH" >&2; exit 1 ;; \
    esac; \
    fetch() { \
      curl -fsSL --retry 5 --retry-all-errors --retry-delay 3 "$1" -o /tmp/pkg.tar.gz; \
      echo "$2  /tmp/pkg.tar.gz" | sha256sum -c -; \
      tar -xzf /tmp/pkg.tar.gz -C /usr/local/bin "$3"; \
      rm /tmp/pkg.tar.gz; \
    }; \
    fetch "https://github.com/aquasecurity/trivy/releases/download/v${TRIVY_VERSION}/trivy_${TRIVY_VERSION}_${trivy_arch}.tar.gz" "$trivy_sum" trivy; \
    fetch "https://github.com/gitleaks/gitleaks/releases/download/v${GITLEAKS_VERSION}/gitleaks_${GITLEAKS_VERSION}_linux_${gitleaks_arch}.tar.gz" "$gitleaks_sum" gitleaks; \
    fetch "https://github.com/sqlc-dev/sqlc/releases/download/v${SQLC_VERSION}/sqlc_${SQLC_VERSION}_linux_${sqlc_arch}.tar.gz" "$sqlc_sum" sqlc

# Ferramentas Go, verificadas pelo banco de checksums do Go (sum.golang.org).
RUN go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@${GOLANGCI_LINT_VERSION} \
    && go install golang.org/x/vuln/cmd/govulncheck@${GOVULNCHECK_VERSION} \
    && rm -rf /root/.cache/go-build

RUN git config --global --add safe.directory /src

WORKDIR /src
ENTRYPOINT ["bash", "scripts/security-check.sh"]
