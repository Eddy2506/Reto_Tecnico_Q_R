# Build
FROM golang:1.22-alpine AS builder
WORKDIR /src

RUN apk add --no-cache git ca-certificates

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /out/server ./cmd/server

# Runtime
FROM alpine:3.20
WORKDIR /app

RUN apk add --no-cache ca-certificates wget \
	&& adduser -D -H -u 10001 appuser

COPY --from=builder /out/server /app/server

USER appuser
EXPOSE 8080

HEALTHCHECK --interval=10s --timeout=3s --retries=5 \
	CMD wget -qO- http://127.0.0.1:8080/health || exit 1

ENTRYPOINT ["/app/server"]
