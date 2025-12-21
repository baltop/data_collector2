# Build stage
FROM golang:1.24-alpine AS builder

WORKDIR /app

# Install build dependencies
RUN apk add --no-cache gcc musl-dev

# Copy go mod and sum files
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build the application
RUN CGO_ENABLED=1 GOOS=linux go build -o main ./cmd/server

# Run stage
FROM alpine:latest

WORKDIR /app

# Install runtime dependencies for CGO
RUN apk add --no-cache ca-certificates musl

# Copy the binary from builder
COPY --from=builder /app/main .

# Expose port (AWS App Runner uses PORT environment variable, defaults to 8080)
EXPOSE 8080

# Run the app
CMD ["./main"]
