# Imagem "web": compila o Angular e serve a interface com o Caddy, que também
# faz o proxy de /api para o back-end e obtém o certificado HTTPS sozinho.
# Construída a partir da raiz do repositório (usa o package-lock.json do monorepo):
#   docker build -f apps/frontend/Dockerfile -t corretor-web .
FROM node:24-alpine AS build
WORKDIR /app
COPY package.json package-lock.json ./
COPY apps/frontend/package.json apps/frontend/
RUN npm ci --no-audit --no-fund
COPY apps/frontend apps/frontend
RUN npm run build --workspace frontend

FROM caddy:2.10-alpine
COPY deploy/Caddyfile /etc/caddy/Caddyfile
COPY --from=build /app/apps/frontend/dist/frontend/browser /srv
