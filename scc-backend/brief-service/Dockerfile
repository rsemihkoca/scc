# Dev image: Go toolchain + air. The source is bind-mounted; air rebuilds on save.
FROM golang:1.27-alpine
RUN apk add --no-cache wget && go install github.com/air-verse/air@latest
WORKDIR /src/brief-service
CMD ["air", "--build.cmd", "go build -o /tmp/bin .", "--build.bin", "/tmp/bin", \
     "--build.include_ext", "go,sql", "--build.exclude_dir", "tests,data", "--tmp_dir", "/tmp/air", \
     "--build.poll", "true", "--build.poll_interval", "500"]
