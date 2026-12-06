# Two targets:
#   dev  — Vite dev server with hot reload; the source is bind-mounted (docker compose).
#   prod — the built static files served by nginx (unprivileged), which also forwards the API.
FROM oven/bun:1.4-alpine AS dev
WORKDIR /app
CMD ["sh", "-c", "bun install --frozen-lockfile && bun run dev"]

FROM oven/bun:1.4-alpine AS build
WORKDIR /app
COPY package.json bun.lock bunfig.toml ./
RUN bun install --frozen-lockfile
COPY . .
RUN bun run build

FROM nginxinc/nginx-unprivileged:alpine AS prod
COPY nginx.conf.template /etc/nginx/templates/default.conf.template
COPY --from=build /app/dist /usr/share/nginx/html
EXPOSE 8080
