# Сборка статики
FROM node:22-alpine AS build
WORKDIR /app
COPY package.json package-lock.json ./
RUN npm ci
COPY . .
RUN npm run build

# nginx: отдаёт панель, проксирует /api/* в Go-сервис и закрывает всё общим паролем
FROM nginx:1.29-alpine
ENV API_UPSTREAM=smart-path:8080 \
    PANEL_USER=team \
    NGINX_ENVSUBST_FILTER=^API_
COPY deploy/default.conf.template /etc/nginx/templates/default.conf.template
COPY --chmod=755 deploy/10-htpasswd.sh /docker-entrypoint.d/10-htpasswd.sh
COPY --from=build /app/dist /usr/share/nginx/html
