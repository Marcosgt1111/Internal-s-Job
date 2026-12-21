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
# A imagem unprivileged roda sem root: escuta em 8080 (HTTP, só redireciona) e 8443 (HTTPS).
# O certificado não entra na imagem: vem de ./certs, montado pelo docker-compose.prod.yml.
FROM nginxinc/nginx-unprivileged:1.31-alpine AS prod
# Aplica as correções de segurança dos pacotes do Alpine publicadas depois da imagem base.
USER root
RUN apk upgrade --no-cache || (sleep 5 && apk upgrade --no-cache) || (sleep 15 && apk upgrade --no-cache)
USER 101
# O modelo vira /etc/nginx/conf.d/default.conf ao subir, com a porta HTTPS do redirecionamento.
COPY nginx.conf.template /etc/nginx/templates/default.conf.template
COPY security-headers.conf /etc/nginx/snippets/security-headers.conf
COPY --from=build /app/dist /usr/share/nginx/html
EXPOSE 8080 8443
