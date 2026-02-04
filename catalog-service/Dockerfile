FROM golang:1.21-alpine AS builder

# Install build dependencies
RUN apk add --no-cache git

WORKDIR /app

# Copy go mod files
COPY go.mod go.sum ./
RUN go mod download

# Copy catalog-service source code
COPY catalog-service/ ./catalog-service/

WORKDIR /app/catalog-service

# Build the application
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o main .

# Final stage
FROM alpine:latest

# Install ca-certificates, wget for healthcheck, postgresql-client for migrations
RUN apk --no-cache add ca-certificates tzdata wget postgresql-client

WORKDIR /root/

# Copy the binary from builder
COPY --from=builder /app/catalog-service/main .

# Copy migrations and entrypoint
COPY --from=builder /app/catalog-service/migrations ./migrations
COPY --from=builder /app/catalog-service/entrypoint.sh ./entrypoint.sh
RUN chmod +x ./entrypoint.sh

EXPOSE 8083

# Health check endpoint
HEALTHCHECK --interval=30s --timeout=10s --start-period=40s --retries=3 \
  CMD wget --quiet --tries=1 --spider http://localhost:8083/api/v1/health || exit 1

CMD ["./entrypoint.sh"]
