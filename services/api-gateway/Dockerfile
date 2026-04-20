# ─── Build stage ──────────────────────────────────────────────────────────────
FROM golang:1.22-alpine AS builder

WORKDIR /workspace

# Disable Go workspace so go.mod replace directives are used instead
ENV GOWORK=off

# Copy shared module (referenced via replace in go.mod)
COPY shared/ ./shared/

# Copy this service only
COPY services/api-gateway/ ./services/api-gateway/

WORKDIR /workspace/services/api-gateway

RUN go mod download
RUN CGO_ENABLED=0 GOOS=linux go build -o /app ./cmd/...

# ─── Runtime stage ────────────────────────────────────────────────────────────
FROM alpine:3.19 AS runtime

RUN apk add --no-cache ca-certificates tzdata

COPY --from=builder /app /app

EXPOSE 8080

COPY scripts/wait-for-rabbitmq.sh /wait-for-rabbitmq.sh
RUN chmod +x /wait-for-rabbitmq.sh

CMD ["sh", "-c", "/wait-for-rabbitmq.sh && /app"]
