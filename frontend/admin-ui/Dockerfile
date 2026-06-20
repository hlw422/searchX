# Multi-stage build for React + Vite application (Ant Design Pro)
# Stage 1: Build the application
FROM node:20-alpine AS builder

# Set working directory
WORKDIR /app

# Copy package files
COPY package*.json ./

# Install all dependencies (including devDependencies for build)
RUN npm ci && npm cache clean --force

# Copy source code
COPY . .

# Build the application (skip tsc type check, just run vite build)
RUN npx vite build

# Stage 2: Serve with Nginx
FROM nginx:alpine

# Remove default nginx configuration
RUN rm /etc/nginx/conf.d/default.conf

# Copy custom nginx configuration
COPY nginx.conf /etc/nginx/conf.d/

# Copy built application from builder stage
COPY --from=builder /app/dist /usr/share/nginx/html

# Create non-root user
RUN addgroup -g 1001 -S searchx && \
    adduser -u 1001 -S searchx -G searchx

# Change ownership of nginx directories
RUN chown -R searchx:searchx /var/cache/nginx && \
    chown -R searchx:searchx /var/log/nginx && \
    chown -R searchx:searchx /etc/nginx/conf.d && \
    touch /var/run/nginx.pid && \
    chown -R searchx:searchx /var/run/nginx.pid

# Switch to non-root user
USER searchx

# Expose port 80
EXPOSE 80

# Health check
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
    CMD curl -f http://localhost:80/ || exit 1

# Start nginx
CMD ["nginx", "-g", "daemon off;"]