# Dev image: Go toolchain + air. The source (all of scc-backend) is bind-mounted; air rebuilds the
# brief service when it or the dsl module it imports changes.
FROM golang:1.27-alpine
RUN apk add --no-cache wget && go install github.com/air-verse/air@v1.67.4
WORKDIR /src/brief-service
CMD ["air", "--root", "/src", "--tmp_dir", "/tmp/air", \
     "--build.cmd", "cd /src/brief-service && go build -o /tmp/bin .", "--build.bin", "/tmp/bin", \
     "--build.include_ext", "go,sql", "--build.exclude_dir", "brief-service/tests,dsl/tests", \
     "--build.poll", "true", "--build.poll_interval", "500"]
