# Stage 1: Build
FROM golang:1.25-alpine AS builder
RUN apk add --no-cache git bash

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY ./cmd/gateway ./cmd/gateway
COPY ./internal ./internal
COPY ./proto ./proto

RUN go build -o gateway ./cmd/gateway/main.go

# Stage 2: Runtime
FROM alpine:latest
WORKDIR /app
RUN apk add --no-cache ca-certificates

COPY --from=builder /app/gateway .

EXPOSE 8080
CMD ["./gateway"]