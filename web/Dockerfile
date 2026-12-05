# syntax=docker/dockerfile:1
# Builds one Angular app of the workspace: --build-arg APP=web | admin
FROM node:22-alpine AS build
WORKDIR /app
COPY package.json package-lock.json ./
RUN --mount=type=cache,target=/root/.npm npm ci --no-audit --no-fund
COPY . .
ARG APP=web
RUN npx ng build ${APP} --configuration production

FROM caddy:2-alpine
ARG APP=web
COPY Caddyfile /etc/caddy/Caddyfile
COPY --from=build /app/dist/${APP}/browser /srv
EXPOSE 80
