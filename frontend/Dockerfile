FROM node:24-alpine AS base
WORKDIR /app
COPY package.json package-lock.json ./
RUN npm ci

# Desenvolvimento: o código vem do volume montado pelo docker-compose.yml.
FROM base AS dev
EXPOSE 5173
CMD ["npm", "run", "dev", "--", "--host", "0.0.0.0"]

FROM base AS build
COPY . .
RUN npm run build

# Execução: arquivos estáticos servidos pelo nginx, que também repassa /api ao backend.
# A imagem unprivileged roda sem root e escuta na porta 8080.
FROM nginxinc/nginx-unprivileged:1.31-alpine AS prod
# Aplica as correções de segurança dos pacotes do Alpine publicadas depois da imagem base.
USER root
RUN apk upgrade --no-cache || (sleep 5 && apk upgrade --no-cache) || (sleep 15 && apk upgrade --no-cache)
USER 101
COPY nginx.conf /etc/nginx/conf.d/default.conf
COPY security-headers.conf /etc/nginx/snippets/security-headers.conf
COPY --from=build /app/dist /usr/share/nginx/html
EXPOSE 8080
