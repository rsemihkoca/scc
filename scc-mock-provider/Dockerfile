# The mock SMS/email provider. The Go toolchain stays in the image so `make test` runs its tests in it.
FROM golang:1.27-alpine
WORKDIR /src
COPY . .
RUN go build -o /usr/local/bin/mock-provider .
CMD ["mock-provider"]
