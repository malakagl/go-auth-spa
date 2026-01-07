# Build stage
FROM golang:1.25-alpine AS builder

# Install build dependencies
RUN apk add --no-cache gcc musl-dev

WORKDIR /app

# Copy go mod and sum files
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download

# Copy source code
COPY . .

# Build the application
# CGO_ENABLED=1 is required for go-sqlite3
RUN CGO_ENABLED=1 GOOS=linux go build -o server cmd/server/main.go

# Final stage
FROM alpine:latest

WORKDIR /app

# Install runtime dependencies for sqlite3
RUN apk add --no-cache sqlite-libs

# Copy binary from builder
COPY --from=builder /app/server .

# Create directory for database
RUN mkdir -p /data

# Set environment variables
ENV PORT=8080
ENV DB_PATH=/data/auth.db

# Expose port
EXPOSE 8080

# Run the binary
CMD ["./server"]
