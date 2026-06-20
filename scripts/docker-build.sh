#!/bin/bash

# SearchX Docker Build Script
# This script builds all Docker images for SearchX platform

set -e

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Default values
VERSION=${VERSION:-"1.0.0"}
BUILD_TIME=$(date -u +"%Y-%m-%dT%H:%M:%SZ")
PUSH=${PUSH:-"false"}
REGISTRY=${REGISTRY:-""}

# Function to print colored output
print_info() {
    echo -e "${GREEN}[INFO]${NC} $1"
}

print_warn() {
    echo -e "${YELLOW}[WARN]${NC} $1"
}

print_error() {
    echo -e "${RED}[ERROR]${NC} $1"
}

# Function to build a service
build_service() {
    local service_name=$1
    local dockerfile=${2:-"Dockerfile"}
    local context=${3:-"."}

    print_info "Building ${service_name}..."

    if [ -n "$REGISTRY" ]; then
        local image_name="${REGISTRY}/searchx-${service_name}:${VERSION}"
    else
        local image_name="searchx-${service_name}:${VERSION}"
    fi

    docker build \
        --build-arg VERSION=${VERSION} \
        --build-arg BUILD_TIME=${BUILD_TIME} \
        --build-arg SERVICE_NAME=${service_name} \
        -f ${dockerfile} \
        -t ${image_name} \
        -t "searchx-${service_name}:latest" \
        ${context}

    if [ "$PUSH" = "true" ] && [ -n "$REGISTRY" ]; then
        print_info "Pushing ${image_name}..."
        docker push ${image_name}
    fi

    print_info "✅ ${service_name} built successfully"
}

# Function to build frontend
build_frontend() {
    local name=$1
    local context="./frontend/${name}"

    print_info "Building ${name}..."

    if [ -n "$REGISTRY" ]; then
        local image_name="${REGISTRY}/searchx-${name}:${VERSION}"
    else
        local image_name="searchx-${name}:${VERSION}"
    fi

    docker build \
        -f "${context}/Dockerfile" \
        -t ${image_name} \
        -t "searchx-${name}:latest" \
        ${context}

    if [ "$PUSH" = "true" ] && [ -n "$REGISTRY" ]; then
        print_info "Pushing ${image_name}..."
        docker push ${image_name}
    fi

    print_info "✅ ${name} built successfully"
}

# Main build process
main() {
    print_info "Starting SearchX Docker build process..."
    print_info "Version: ${VERSION}"
    print_info "Build Time: ${BUILD_TIME}"

    # Build Go microservices
    local services=(
        "gateway"
        "user-service"
        "search-service"
        "index-service"
        "crawler-service"
        "content-service"
        "recommend-service"
        "analytics-service"
        "ai-service"
    )

    for service in "${services[@]}"; do
        build_service "${service}"
    done

    # Build frontend services
    build_frontend "search-ui"
    build_frontend "admin-ui"

    print_info "🎉 All SearchX Docker images built successfully!"
    print_info ""
    print_info "Available images:"
    docker images | grep "searchx-"
}

# Parse command line arguments
while [[ $# -gt 0 ]]; do
    case $1 in
        --version)
            VERSION="$2"
            shift 2
            ;;
        --push)
            PUSH="true"
            shift
            ;;
        --registry)
            REGISTRY="$2"
            shift 2
            ;;
        --help)
            echo "Usage: $0 [OPTIONS]"
            echo ""
            echo "Options:"
            echo "  --version VERSION    Set version (default: 1.0.0)"
            echo "  --push               Push images to registry"
            echo "  --registry REGISTRY  Set registry URL"
            echo "  --help               Show this help message"
            exit 0
            ;;
        *)
            print_error "Unknown option: $1"
            exit 1
            ;;
    esac
done

# Run main function
main