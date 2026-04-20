# ─── Build stage ──────────────────────────────────────────────────────────────
FROM golang:1.22-alpine AS builder

WORKDIR /workspace

ENV GOWORK=off

COPY shared/ ./shared/
COPY services/inventory-service/ ./services/inventory-service/

WORKDIR /workspace/services/inventory-service

RUN go mod download
RUN CGO_ENABLED=0 GOOS=linux go build -o /app ./cmd/...

# ─── Runtime stage ────────────────────────────────────────────────────────────
FROM alpine:3.19 AS runtime

RUN apk add --no-cache ca-certificates tzdata

COPY --from=builder /app /app

EXPOSE 8083

COPY scripts/wait-for-rabbitmq.sh /wait-for-rabbitmq.sh
RUN chmod +x /wait-for-rabbitmq.sh

CMD ["sh", "-c", "/wait-for-rabbitmq.sh && /app"]
