# Build stage
FROM golang:1.21-alpine AS builder

WORKDIR /app

# Copy go mod files (from root context)
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY auth-service/ ./auth-service/

# Build the application
WORKDIR /app/auth-service
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o main .

# Runtime stage
FROM alpine:latest

RUN apk --no-cache add ca-certificates tzdata
WORKDIR /root/

# Copy the binary from builder
COPY --from=builder /app/auth-service/main .

# Expose port
EXPOSE 8081

# Run the binary
CMD ["./main"]
