# Stage 1: Build
FROM golang:1.25-alpine AS builder

# Install git (needed for Go modules)
RUN apk add --no-cache git bash

WORKDIR /app

# Copy Go modules
COPY go.mod go.sum ./
RUN go mod download

# Copy project source
COPY ./cmd/order ./cmd/order
COPY ./internal ./internal
COPY ./proto ./proto

# Build the binary
RUN go build -o order-service ./cmd/order/main.go

# Stage 2: Runtime
FROM alpine:latest

WORKDIR /app

# Install CA certificates (for gRPC)
RUN apk add --no-cache ca-certificates

# Copy built binary
COPY --from=builder /app/order-service .

# Expose gRPC port
EXPOSE 50051

CMD ["./order-service"]