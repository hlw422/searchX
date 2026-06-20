#!/bin/bash

# SearchX Docker Deploy Script
# This script deploys SearchX platform using docker-compose

set -e

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Default values
ENVIRONMENT=${ENVIRONMENT:-"development"}
COMPOSE_FILE="docker-compose.yml"
COMPOSE_PROFILES=""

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

# Function to check prerequisites
check_prerequisites() {
    print_info "Checking prerequisites..."

    # Check if Docker is installed
    if ! command -v docker &> /dev/null; then
        print_error "Docker is not installed. Please install Docker first."
        exit 1
    fi

    # Check if Docker Compose is installed
    if ! command -v docker-compose &> /dev/null; then
        print_error "Docker Compose is not installed. Please install Docker Compose first."
        exit 1
    fi

    # Check if .env file exists
    if [ ! -f .env ]; then
        print_warn ".env file not found. Using .env.example as template..."
        if [ -f .env.example ]; then
            cp .env.example .env
            print_info "Created .env file from .env.example"
        else
            print_error ".env.example file not found. Please create .env file manually."
            exit 1
        fi
    fi

    print_info "✅ Prerequisites check passed"
}

# Function to start services
start_services() {
    local profiles=$1

    print_info "Starting SearchX services..."

    if [ -n "$profiles" ]; then
        docker-compose --profile $profiles up -d
    else
        docker-compose up -d
    fi

    print_info "✅ SearchX services started successfully"
    print_info ""
    print_info "Service URLs:"
    print_info "  - Gateway:        http://localhost:${GATEWAY_PORT:-8080}"
    print_info "  - Search UI:      http://localhost:${SEARCH_UI_PORT:-3000}"
    print_info "  - Admin UI:       http://localhost:${ADMIN_UI_PORT:-3001}"
    print_info "  - Prometheus:     http://localhost:${PROMETHEUS_PORT:-9090}"
    print_info "  - Grafana:        http://localhost:${GRAFANA_PORT:-3000}"
    print_info "  - MinIO Console:  http://localhost:${MINIO_CONSOLE_PORT:-9001}"
    print_info ""
    print_info "Default credentials:"
    print_info "  - Grafana: admin / ${GRAFANA_PASSWORD:-admin}"
    print_info "  - MinIO: ${MINIO_ACCESS_KEY:-minioadmin} / ${MINIO_SECRET_KEY:-minioadmin}"
    print_info "  - MySQL: ${MYSQL_USER:-searchx} / ${MYSQL_PASSWORD:-searchx123}"
}

# Function to stop services
stop_services() {
    print_info "Stopping SearchX services..."
    docker-compose down
    print_info "✅ SearchX services stopped"
}

# Function to restart services
restart_services() {
    print_info "Restarting SearchX services..."
    docker-compose restart
    print_info "✅ SearchX services restarted"
}

# Function to show logs
show_logs() {
    local service=$1
    if [ -n "$service" ]; then
        docker-compose logs -f $service
    else
        docker-compose logs -f
    fi
}

# Function to show status
show_status() {
    print_info "SearchX services status:"
    docker-compose ps
}

# Function to clean up
cleanup() {
    print_warn "This will remove all containers, networks, and volumes!"
    read -p "Are you sure? (y/N): " -n 1 -r
    echo
    if [[ $REPLY =~ ^[Yy]$ ]]; then
        print_info "Cleaning up SearchX..."
        docker-compose down -v --remove-orphans
        print_info "✅ Cleanup completed"
    else
        print_info "Cleanup cancelled"
    fi
}

# Function to show help
show_help() {
    echo "SearchX Docker Deploy Script"
    echo ""
    echo "Usage: $0 [COMMAND] [OPTIONS]"
    echo ""
    echo "Commands:"
    echo "  start [PROFILES]    Start services (optional: monitoring, frontend)"
    echo "  stop                Stop services"
    echo "  restart             Restart services"
    echo "  logs [SERVICE]      Show logs (optional: specific service)"
    echo "  status              Show services status"
    echo "  cleanup             Remove all containers, networks, and volumes"
    echo "  help                Show this help message"
    echo ""
    echo "Options:"
    echo "  --env ENV           Set environment (development/staging/production)"
    echo ""
    echo "Examples:"
    echo "  $0 start                  # Start all services"
    echo "  $0 start monitoring       # Start with monitoring stack"
    echo "  $0 logs gateway           # Show gateway logs"
    echo "  $0 status                 # Show services status"
}

# Parse command line arguments
COMMAND=""
SERVICE=""

while [[ $# -gt 0 ]]; do
    case $1 in
        start|stop|restart|logs|status|cleanup|help)
            COMMAND="$1"
            shift
            ;;
        --env)
            ENVIRONMENT="$2"
            shift 2
            ;;
        monitoring|frontend)
            if [ "$COMMAND" = "start" ]; then
                COMPOSE_PROFILES="$1"
            else
                SERVICE="$1"
            fi
            shift
            ;;
        *)
            if [ "$COMMAND" = "logs" ]; then
                SERVICE="$1"
            else
                print_error "Unknown option: $1"
                exit 1
            fi
            shift
            ;;
    esac
done

# Load environment variables
if [ -f .env ]; then
    export $(cat .env | grep -v '^#' | xargs)
fi

# Execute command
case $COMMAND in
    start)
        check_prerequisites
        start_services "$COMPOSE_PROFILES"
        ;;
    stop)
        stop_services
        ;;
    restart)
        restart_services
        ;;
    logs)
        show_logs "$SERVICE"
        ;;
    status)
        show_status
        ;;
    cleanup)
        cleanup
        ;;
    help|*)
        show_help
        ;;
esac