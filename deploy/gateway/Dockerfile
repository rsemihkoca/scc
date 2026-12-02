# Build context: repository root.
FROM oven/bun:1.4 AS ui
WORKDIR /ui
COPY scc-client/package.json scc-client/bun.lock ./
RUN bun install --frozen-lockfile
COPY scc-client/ ./
RUN bun run build

FROM golang:1.27-alpine AS build
WORKDIR /src
COPY scc-backend/go.mod scc-backend/go.sum ./
RUN go mod download
COPY scc-backend/ ./
ARG VERSION=dev
RUN CGO_ENABLED=0 go build -ldflags "-s -w -X main.version=${VERSION}" -o /out/gateway ./cmd/gateway

FROM alpine:3.22
RUN apk add --no-cache ca-certificates wget
COPY --from=ui /ui/dist /srv/www
COPY --from=build /out/gateway /usr/local/bin/gateway
EXPOSE 8080
USER nobody
ENTRYPOINT ["/usr/local/bin/gateway"]
