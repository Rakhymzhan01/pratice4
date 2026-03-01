# Stage 1: Build
FROM golang:1.21-alpine AS builder

# Install CA certificates for scratch stage
RUN apk add --no-cache ca-certificates git

WORKDIR /app

# Copy go mod files FIRST (for better layer caching)
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download

# Copy source code
COPY . .

# Build the application with static linking
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -a -installsuffix cgo -o myapp ./cmd/api/main.go

# Stage 2: Scratch (smallest possible image)
FROM scratch

# Copy CA certificates from builder
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/

# Copy the binary from builder
COPY --from=builder /app/myapp /myapp

# Expose port
EXPOSE 8000

# Run the application
ENTRYPOINT ["/myapp"]