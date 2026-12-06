# The mock SMS provider and the mock email provider: two services from one engine (provider/),
# chosen with SERVICE=sms|email. Targets as brief-service's (D36):
#   dev  — Go toolchain; the source is bind-mounted, `make test` runs the tests in it.
#   prod — the binary alone on a distroless, non-root base.
ARG SERVICE=sms

FROM golang:1.27-alpine AS dev
ARG SERVICE
ENV SERVICE=${SERVICE} GOWORK=off
WORKDIR /src
CMD ["sh", "-c", "go run ./${SERVICE}"]

FROM golang:1.27-alpine AS build
ARG SERVICE
ENV GOWORK=off
WORKDIR /src
COPY . .
RUN --mount=type=cache,target=/root/.cache/go-build CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/provider ./${SERVICE}

FROM gcr.io/distroless/static-debian12:nonroot AS prod
COPY --from=build /out/provider /provider
EXPOSE 8080
ENTRYPOINT ["/provider"]
