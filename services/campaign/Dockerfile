# Go toolchain + air. The source is bind-mounted (docker-compose.yml); air rebuilds on save.
FROM golang:1.27-alpine
RUN apk add --no-cache wget && go install github.com/air-verse/air@latest
WORKDIR /src
