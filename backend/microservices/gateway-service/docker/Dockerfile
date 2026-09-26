# Build stage
FROM golang:1.24.3-alpine AS builder

WORKDIR /app

# Copy go mod and sum files
COPY go.mod go.sum ./

# Download dependencies
RUN --mount=type=cache,target=/go/pkg/mod \
    go mod download

# Copy source code
COPY . .

# Build the application. No -a: that recompiles the whole stdlib and every dependency on
# each build and exhausts memory when several services build at once. The cache mounts
# keep compiled dependencies between builds and shared by all the Go services.
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o main ./microservices/gateway-service/api/cmd/

# Final stage
FROM alpine:latest

RUN apk --no-cache add ca-certificates

WORKDIR /root/

# Copy the binary from builder stage
COPY --from=builder /app/main .

# Copy .env file if exists
COPY --from=builder /app/.env* ./

EXPOSE 8080

CMD ["./main"]
