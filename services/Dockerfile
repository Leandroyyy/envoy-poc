# Build stage
FROM golang:1.21-alpine AS builder

WORKDIR /build

# Copy go mod files
COPY go.mod ./

# Copy source code
COPY main.go ./

# Build
RUN go build -o service main.go

# Runtime stage
FROM alpine:latest

WORKDIR /app

# Copy binary from builder
COPY --from=builder /build/service .

# Expose port (will be overridden by docker-compose)
EXPOSE 8000

CMD ["./service"]
