# Matches catalog-service: build from service directory with main.go at root
FROM golang:1.21-alpine AS builder
RUN apk add --no-cache git

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download

COPY booking-service/ ./booking-service/

WORKDIR /app/booking-service
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o main .

# Final image
FROM alpine:latest
RUN apk --no-cache add ca-certificates tzdata
WORKDIR /root/
COPY --from=builder /app/booking-service/main .
EXPOSE 8084
CMD ["./main"]
