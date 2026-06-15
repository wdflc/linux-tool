FROM golang:1.22-alpine AS builder
RUN apk add --no-cache git linux-headers
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /build/c4p .

FROM alpine:3.19
RUN apk add --no-cache perf perl linux-tools
COPY --from=builder /build/c4p /usr/local/bin/c4p
COPY --from=builder /src/Dockerfile.test /Dockerfile.test
ENTRYPOINT ["c4p"]
CMD ["--help"]
