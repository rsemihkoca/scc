# Go toolchain + air (docker-compose.yml). Source is bind-mounted, air rebuilds on save.
FROM golang:1.27-alpine
RUN apk add --no-cache wget && go install github.com/air-verse/air@latest
WORKDIR /src/scc-backend
