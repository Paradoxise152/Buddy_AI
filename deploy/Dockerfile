# Build stage
FROM golang:1.24-alpine AS builder

# Enable Go modules and set proxy for faster downloads and caching
ENV GO111MODULE=on \
    GOPROXY=https://goproxy.io,direct

WORKDIR /app

# Install build tools if necessary (e.g. git)
# RUN apk add --no-cache git

# Copy go mod and sum files
COPY go.mod go.sum ./

# Download dependencies using cache mount
# This allows the docker build to reuse the module cache across builds
RUN --mount=type=cache,target=/go/pkg/mod \
    go mod download

# Copy source code
COPY . .

# Build the application using cache mounts
# - /go/pkg/mod: Reuse downloaded modules
# - /root/.cache/go-build: Reuse build artifacts (intermediate object files)
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    go build -o main ./cmd/api/main.go

# Run stage
FROM alpine:latest

WORKDIR /app

# Copy binary from builder
COPY --from=builder /app/main .

# Copy config file
COPY config.yaml .

# Expose port
EXPOSE 8080

# Run the binary
CMD ["./main"]
