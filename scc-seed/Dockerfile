# Init container: builds and runs the seed once for one brand, then exits. The source is bind-mounted.
FROM golang:1.27-alpine
WORKDIR /src
CMD ["go", "run", "."]
