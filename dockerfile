# ----------------------------
# 1. BUILD STAGE
# ----------------------------
FROM golang:1.25-alpine AS builder

WORKDIR /app

# Install dependencies
RUN apk add --no-cache git

# Copy go.mod and go.sum first for caching
COPY go.mod go.sum ./
RUN go mod download

# Copy the rest of the code
COPY . .

# Build the API binary
RUN go build -o server ./cmd/api

# ----------------------------
# 2. RUNTIME STAGE
# ----------------------------
FROM alpine:3.20

WORKDIR /app

# Add CA certificates (important for HTTPS)
RUN apk add --no-cache ca-certificates

# Copy binary from the builder stage
COPY --from=builder /app/server .

# Expose API port
EXPOSE 8080

# Start API
CMD ["./server"]
