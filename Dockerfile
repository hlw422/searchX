# SearchX Multi-stage Dockerfile
# Build stage
FROM golang:1.24-alpine AS builder

# Install build dependencies
RUN apk add --no-cache git ca-certificates tzdata

# Set Go proxy for faster downloads
ENV GOPROXY=https://goproxy.cn,direct

# Set working directory
WORKDIR /app

# Copy go mod files first for better caching
COPY go.mod ./

# Copy source code (needed for go mod tidy to resolve imports)
COPY . .

# Generate go.sum and download dependencies
RUN go mod tidy && go mod download

# Build arguments
ARG VERSION=dev
ARG BUILD_TIME
ARG SERVICE_NAME
ARG SERVICE_PORT=8080

# Build the service with verbose error output
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -v \
    -ldflags "-s -w -X main.version=${VERSION} -X main.buildTime=${BUILD_TIME}" \
    -o /app/bin/${SERVICE_NAME} \
    cmd/${SERVICE_NAME}/main.go 2>&1 || (echo "BUILD FAILED" && exit 1)

# Runtime stage
FROM alpine:3.19 AS runtime

# Re-declare build args for runtime stage
ARG SERVICE_NAME
ARG SERVICE_PORT=8080

# Convert to ENV so it's available at runtime
ENV SERVICE_NAME=${SERVICE_NAME}

# Install runtime dependencies
RUN apk add --no-cache \
    ca-certificates \
    tzdata \
    curl \
    procps \
    && rm -rf /var/cache/apk/*

# Create non-root user
RUN addgroup -g 1001 -S searchx && \
    adduser -u 1001 -S searchx -G searchx

# Set working directory
WORKDIR /app

# Copy binary from builder
COPY --from=builder /app/bin/${SERVICE_NAME} /app/${SERVICE_NAME}

# Copy config files
COPY --from=builder /app/config.example.yaml /app/config.yaml

# Create necessary directories
RUN mkdir -p /app/logs /app/data && \
    chown -R searchx:searchx /app

# Switch to non-root user
USER searchx

# Expose main port
EXPOSE ${SERVICE_PORT}

# Health check - verify the process is running
# Use pgrep -f because Alpine's pgrep -x has a 15-char process name limit
HEALTHCHECK --interval=15s --timeout=3s --start-period=15s --retries=3 \
    CMD pgrep -f "/app/${SERVICE_NAME}" > /dev/null || exit 1

# Run the service - use shell form to expand variable
ENTRYPOINT /app/${SERVICE_NAME} -config /app/config.yaml
