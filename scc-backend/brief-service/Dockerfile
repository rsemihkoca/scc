# Built from scc-backend (the Go workspace: brief-service + dsl). Two targets:
#   dev  — Go toolchain + air; the source is bind-mounted and rebuilt on change (docker compose).
#   prod — the service binary alone on a distroless, non-root base (deploy).

# air, built once in its own stage: its module and build caches stay out of the dev image.
FROM golang:1.27-alpine AS air
RUN go install github.com/air-verse/air@v1.67.4

FROM golang:1.27-alpine AS dev
COPY --from=air /go/bin/air /usr/local/bin/air
WORKDIR /src/brief-service
CMD ["air", "--root", "/src", "--tmp_dir", "/tmp/air", \
     "--build.cmd", "cd /src/brief-service && go build -o /tmp/bin .", "--build.bin", "/tmp/bin", \
     "--build.include_ext", "go,sql", "--build.exclude_dir", "brief-service/tests,dsl/tests", \
     "--build.poll", "true", "--build.poll_interval", "500"]

FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.work ./
COPY dsl/go.mod dsl/go.sum dsl/
COPY brief-service/go.mod brief-service/go.sum brief-service/
RUN --mount=type=cache,target=/go/pkg/mod cd brief-service && go mod download
COPY dsl dsl
COPY brief-service brief-service
RUN --mount=type=cache,target=/go/pkg/mod --mount=type=cache,target=/root/.cache/go-build \
    cd brief-service && CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/brief-service .

FROM gcr.io/distroless/static-debian12:nonroot AS prod
COPY --from=build /out/brief-service /brief-service
EXPOSE 8080
ENTRYPOINT ["/brief-service"]
