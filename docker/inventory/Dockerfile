# Stage 1: Build
FROM golang:1.25-alpine AS builder
RUN apk add --no-cache git bash

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY ./cmd/inventory ./cmd/inventory
COPY ./internal ./internal
COPY ./proto ./proto

RUN go build -o inventory-service ./cmd/inventory/main.go

# Stage 2: Runtime
FROM alpine:latest
WORKDIR /app
RUN apk add --no-cache ca-certificates

COPY --from=builder /app/inventory-service .

EXPOSE 50052
CMD ["./inventory-service"]