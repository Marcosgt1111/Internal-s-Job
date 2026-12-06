# Internal's Job Site

Plataforma interna de gestão de colaboradores, desempenho e promoções. O objetivo é ajudar a empresa a desenvolver e recolocar quem já trabalha nela.

## Stack

- Backend: Go 1.27, `net/http`, `pgx`, `sqlc` e `goose`
- Frontend: React, TypeScript e Vite
- Banco de dados: PostgreSQL 17
- Ambiente: Docker Compose

Não é preciso ter Go nem Node instalados: tudo roda em contêineres.

## Desenvolvimento

1. Copie `.env.example` para `.env` e troque a senha nas três variáveis que a usam.
2. Suba os serviços:

```bash
docker compose up --build
```

3. Em outro terminal, crie os dados fictícios:

```bash
docker compose exec backend go run ./cmd/seed
```

| Serviço | Endereço |
|---|---|
| Frontend | http://localhost:5173 |
| API | http://localhost:8000/api/health |
| PostgreSQL | `localhost:5434` |

O backend não recarrega sozinho. Depois de mudar o código Go, rode `docker compose restart backend`.

## Testes e verificações

```bash
docker compose exec backend go test ./...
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

A aplicação fica em http://localhost:8080. As migrações rodam quando a API inicia.

## Estrutura

- `backend/cmd/api`: entrada da API
- `backend/cmd/seed`: dados fictícios de desenvolvimento
- `backend/db/migrations`: tabelas e restrições em SQL (goose)
- `backend/db/queries`: consultas usadas pelo sqlc
- `backend/internal/reviews`: regras dos alertas de 6 meses
- `backend/internal/store`: código gerado pelo sqlc (não editar)
- `backend/internal/platform`: configuração, banco e HTTP
- `backend/tests/integration`: testes com PostgreSQL real
- `frontend`: interface React
- `.github/workflows/ci.yml`: lint, testes e build das imagens
