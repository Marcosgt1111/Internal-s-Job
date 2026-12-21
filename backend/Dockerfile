# Versão exata: atualize quando o govulncheck apontar correção na biblioteca padrão.
FROM golang:1.27.5-alpine AS base
WORKDIR /src
ENV CGO_ENABLED=0
COPY go.mod go.sum ./
RUN go mod download

# Desenvolvimento: o código vem do volume montado pelo docker-compose.yml.
FROM base AS dev
EXPOSE 8000
CMD ["go", "run", "./cmd/api"]

FROM base AS build
COPY . .
RUN go build -trimpath -ldflags="-s -w" -o /out/api ./cmd/api \
    && go build -trimpath -ldflags="-s -w" -o /out/migrate ./cmd/migrate \
    && go build -trimpath -ldflags="-s -w" -o /out/seed ./cmd/seed \
    && go build -trimpath -ldflags="-s -w" -o /out/create-admin ./cmd/create-admin \
    && go build -trimpath -ldflags="-s -w" -o /out/maintenance ./cmd/maintenance

# Execução: só os binários, sem compilador nem shell.
FROM gcr.io/distroless/static-debian12:nonroot AS prod
COPY --from=build /out/ /app/
USER nonroot:nonroot
EXPOSE 8000
ENTRYPOINT ["/app/api"]
