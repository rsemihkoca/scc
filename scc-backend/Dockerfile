FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
ARG VERSION=dev
RUN CGO_ENABLED=0 go build -ldflags "-s -w -X main.version=${VERSION}" -o /out/server ./cmd/server

FROM alpine:3.22
RUN apk add --no-cache ca-certificates wget \
 && mkdir /data && chown nobody:nobody /data
COPY --from=build /out/server /usr/local/bin/server
EXPOSE 8080
USER nobody
# /data is a named volume: the SQLite file (and its seed) survives redeploys.
VOLUME /data
ENTRYPOINT ["/usr/local/bin/server"]
