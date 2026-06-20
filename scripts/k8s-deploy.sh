#!/bin/bash

# SearchX Kubernetes Deployment Script
# This script deploys SearchX platform to Kubernetes

set -e

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Default values
NAMESPACE="searchx"
MONITORING_NAMESPACE="searchx-monitoring"
KUBECONFIG=${KUBECONFIG:-"$HOME/.kube/config"}
DRY_RUN=${DRY_RUN:-"false"}
SKIP_MONITORING=${SKIP_MONITORING:-"false"}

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

    # Check if kubectl is installed
    if ! command -v kubectl &> /dev/null; then
        print_error "kubectl is not installed. Please install kubectl first."
        exit 1
    fi

    # Check if kubeconfig exists
    if [ ! -f "$KUBECONFIG" ]; then
        print_error "kubeconfig not found at $KUBECONFIG"
        exit 1
    fi

    # Check if can connect to cluster
    if ! kubectl cluster-info &> /dev/null; then
        print_error "Cannot connect to Kubernetes cluster. Check your kubeconfig."
        exit 1
    fi

    print_info "✅ Prerequisites check passed"
}

# Function to create namespaces
create_namespaces() {
    print_info "Creating namespaces..."
    
    if [ "$DRY_RUN" = "true" ]; then
        kubectl apply -f deployments/kubernetes/00-namespace.yaml --dry-run=client
    else
        kubectl apply -f deployments/kubernetes/00-namespace.yaml
    fi
    
    print_info "✅ Namespaces created"
}

# Function to apply configurations
apply_configurations() {
    print_info "Applying configurations..."
    
    if [ "$DRY_RUN" = "true" ]; then
        kubectl apply -f deployments/kubernetes/01-configmap.yaml --dry-run=client
        kubectl apply -f deployments/kubernetes/02-secrets.yaml --dry-run=client
    else
        kubectl apply -f deployments/kubernetes/01-configmap.yaml
        kubectl apply -f deployments/kubernetes/02-secrets.yaml
    fi
    
    print_info "✅ Configurations applied"
}

# Function to deploy infrastructure
deploy_infrastructure() {
    print_info "Deploying infrastructure services..."
    
    local services=(
        "10-mysql.yaml"
        "11-redis.yaml"
        "12-elasticsearch.yaml"
        "13-kafka.yaml"
        "14-zookeeper.yaml"
        "15-minio.yaml"
    )
    
    for service in "${services[@]}"; do
        print_info "Deploying $service..."
        if [ "$DRY_RUN" = "true" ]; then
            kubectl apply -f "deployments/kubernetes/$service" --dry-run=client
        else
            kubectl apply -f "deployments/kubernetes/$service"
        fi
    done
    
    print_info "✅ Infrastructure services deployed"
}

# Function to wait for infrastructure
wait_for_infrastructure() {
    print_info "Waiting for infrastructure services to be ready..."
    
    if [ "$DRY_RUN" = "true" ]; then
        print_info "Skipping wait in dry-run mode"
        return
    fi
    
    # Wait for MySQL
    print_info "Waiting for MySQL..."
    kubectl rollout status statefulset/searchx-mysql -n $NAMESPACE --timeout=300s
    
    # Wait for Redis
    print_info "Waiting for Redis..."
    kubectl rollout status statefulset/searchx-redis -n $NAMESPACE --timeout=300s
    
    # Wait for Elasticsearch
    print_info "Waiting for Elasticsearch..."
    kubectl rollout status statefulset/searchx-elasticsearch -n $NAMESPACE --timeout=300s
    
    # Wait for Kafka
    print_info "Waiting for Kafka..."
    kubectl rollout status statefulset/searchx-kafka -n $NAMESPACE --timeout=300s
    
    # Wait for Zookeeper
    print_info "Waiting for Zookeeper..."
    kubectl rollout status statefulset/searchx-zookeeper -n $NAMESPACE --timeout=300s
    
    # Wait for MinIO
    print_info "Waiting for MinIO..."
    kubectl rollout status statefulset/searchx-minio -n $NAMESPACE --timeout=300s
    
    print_info "✅ Infrastructure services are ready"
}

# Function to deploy microservices
deploy_microservices() {
    print_info "Deploying microservices..."
    
    local services=(
        "20-gateway.yaml"
        "21-user-service.yaml"
        "22-search-service.yaml"
        "23-index-service.yaml"
        "24-crawler-service.yaml"
        "25-content-service.yaml"
        "26-recommend-service.yaml"
        "27-analytics-service.yaml"
        "28-ai-service.yaml"
    )
    
    for service in "${services[@]}"; do
        print_info "Deploying $service..."
        if [ "$DRY_RUN" = "true" ]; then
            kubectl apply -f "deployments/kubernetes/$service" --dry-run=client
        else
            kubectl apply -f "deployments/kubernetes/$service"
        fi
    done
    
    print_info "✅ Microservices deployed"
}

# Function to deploy frontend
deploy_frontend() {
    print_info "Deploying frontend services..."
    
    if [ "$DRY_RUN" = "true" ]; then
        kubectl apply -f deployments/kubernetes/30-search-ui.yaml --dry-run=client
        kubectl apply -f deployments/kubernetes/31-admin-ui.yaml --dry-run=client
    else
        kubectl apply -f deployments/kubernetes/30-search-ui.yaml
        kubectl apply -f deployments/kubernetes/31-admin-ui.yaml
    fi
    
    print_info "✅ Frontend services deployed"
}

# Function to deploy monitoring
deploy_monitoring() {
    if [ "$SKIP_MONITORING" = "true" ]; then
        print_warn "Skipping monitoring deployment"
        return
    fi
    
    print_info "Deploying monitoring services..."
    
    if [ "$DRY_RUN" = "true" ]; then
        kubectl apply -f deployments/kubernetes/40-prometheus.yaml --dry-run=client
        kubectl apply -f deployments/kubernetes/41-grafana.yaml --dry-run=client
    else
        kubectl apply -f deployments/kubernetes/40-prometheus.yaml
        kubectl apply -f deployments/kubernetes/41-grafana.yaml
    fi
    
    print_info "✅ Monitoring services deployed"
}

# Function to apply HPA
apply_hpa() {
    print_info "Applying Horizontal Pod Autoscalers..."
    
    if [ "$DRY_RUN" = "true" ]; then
        kubectl apply -f deployments/kubernetes/50-hpa.yaml --dry-run=client
    else
        kubectl apply -f deployments/kubernetes/50-hpa.yaml
    fi
    
    print_info "✅ HPAs applied"
}

# Function to apply ingress
apply_ingress() {
    print_info "Applying Ingress configuration..."
    
    if [ "$DRY_RUN" = "true" ]; then
        kubectl apply -f deployments/kubernetes/60-ingress.yaml --dry-run=client
    else
        kubectl apply -f deployments/kubernetes/60-ingress.yaml
    fi
    
    print_info "✅ Ingress applied"
}

# Function to wait for all deployments
wait_for_deployments() {
    print_info "Waiting for all deployments to be ready..."
    
    if [ "$DRY_RUN" = "true" ]; then
        print_info "Skipping wait in dry-run mode"
        return
    fi
    
    local deployments=(
        "searchx-gateway"
        "searchx-user-service"
        "searchx-search-service"
        "searchx-index-service"
        "searchx-crawler-service"
        "searchx-content-service"
        "searchx-recommend-service"
        "searchx-analytics-service"
        "searchx-ai-service"
        "searchx-search-ui"
        "searchx-admin-ui"
    )
    
    for deployment in "${deployments[@]}"; do
        print_info "Waiting for $deployment..."
        kubectl rollout status "deployment/$deployment" -n $NAMESPACE --timeout=300s
    done
    
    print_info "✅ All deployments are ready"
}

# Function to show status
show_status() {
    print_info "SearchX deployment status:"
    echo ""
    
    print_info "Namespaces:"
    kubectl get namespaces | grep -E "(searchx|NAME)"
    echo ""
    
    print_info "Pods in searchx namespace:"
    kubectl get pods -n $NAMESPACE
    echo ""
    
    print_info "Services in searchx namespace:"
    kubectl get services -n $NAMESPACE
    echo ""
    
    if [ "$SKIP_MONITORING" != "true" ]; then
        print_info "Pods in searchx-monitoring namespace:"
        kubectl get pods -n $MONITORING_NAMESPACE
        echo ""
    fi
    
    print_info "Ingress:"
    kubectl get ingress -n $NAMESPACE
    echo ""
    
    print_info "HPA:"
    kubectl get hpa -n $NAMESPACE
}

# Function to show help
show_help() {
    echo "SearchX Kubernetes Deployment Script"
    echo ""
    echo "Usage: $0 [COMMAND] [OPTIONS]"
    echo ""
    echo "Commands:"
    echo "  deploy              Deploy all services (default)"
    echo "  status              Show deployment status"
    echo "  delete              Delete all resources"
    echo "  help                Show this help message"
    echo ""
    echo "Options:"
    echo "  --namespace NS      Set namespace (default: searchx)"
    echo "  --dry-run           Show what would be deployed without applying"
    echo "  --skip-monitoring   Skip monitoring stack deployment"
    echo "  --kubeconfig PATH   Path to kubeconfig file"
    echo ""
    echo "Examples:"
    echo "  $0 deploy                        # Deploy all services"
    echo "  $0 deploy --dry-run              # Show what would be deployed"
    echo "  $0 deploy --skip-monitoring      # Deploy without monitoring"
    echo "  $0 status                        # Show deployment status"
    echo "  $0 delete                        # Delete all resources"
}

# Function to delete resources
delete_resources() {
    print_warn "This will delete all SearchX resources from Kubernetes!"
    read -p "Are you sure? (y/N): " -n 1 -r
    echo
    if [[ $REPLY =~ ^[Yy]$ ]]; then
        print_info "Deleting SearchX resources..."
        
        # Delete in reverse order
        kubectl delete -f deployments/kubernetes/60-ingress.yaml --ignore-not-found
        kubectl delete -f deployments/kubernetes/50-hpa.yaml --ignore-not-found
        kubectl delete -f deployments/kubernetes/41-grafana.yaml --ignore-not-found
        kubectl delete -f deployments/kubernetes/40-prometheus.yaml --ignore-not-found
        kubectl delete -f deployments/kubernetes/31-admin-ui.yaml --ignore-not-found
        kubectl delete -f deployments/kubernetes/30-search-ui.yaml --ignore-not-found
        kubectl delete -f deployments/kubernetes/28-ai-service.yaml --ignore-not-found
        kubectl delete -f deployments/kubernetes/27-analytics-service.yaml --ignore-not-found
        kubectl delete -f deployments/kubernetes/26-recommend-service.yaml --ignore-not-found
        kubectl delete -f deployments/kubernetes/25-content-service.yaml --ignore-not-found
        kubectl delete -f deployments/kubernetes/24-crawler-service.yaml --ignore-not-found
        kubectl delete -f deployments/kubernetes/23-index-service.yaml --ignore-not-found
        kubectl delete -f deployments/kubernetes/22-search-service.yaml --ignore-not-found
        kubectl delete -f deployments/kubernetes/21-user-service.yaml --ignore-not-found
        kubectl delete -f deployments/kubernetes/20-gateway.yaml --ignore-not-found
        kubectl delete -f deployments/kubernetes/15-minio.yaml --ignore-not-found
        kubectl delete -f deployments/kubernetes/14-zookeeper.yaml --ignore-not-found
        kubectl delete -f deployments/kubernetes/13-kafka.yaml --ignore-not-found
        kubectl delete -f deployments/kubernetes/12-elasticsearch.yaml --ignore-not-found
        kubectl delete -f deployments/kubernetes/11-redis.yaml --ignore-not-found
        kubectl delete -f deployments/kubernetes/10-mysql.yaml --ignore-not-found
        kubectl delete -f deployments/kubernetes/02-secrets.yaml --ignore-not-found
        kubectl delete -f deployments/kubernetes/01-configmap.yaml --ignore-not-found
        kubectl delete -f deployments/kubernetes/00-namespace.yaml --ignore-not-found
        
        print_info "✅ All SearchX resources deleted"
    else
        print_info "Deletion cancelled"
    fi
}

# Parse command line arguments
COMMAND="deploy"

while [[ $# -gt 0 ]]; do
    case $1 in
        deploy|status|delete|help)
            COMMAND="$1"
            shift
            ;;
        --namespace)
            NAMESPACE="$2"
            shift 2
            ;;
        --dry-run)
            DRY_RUN="true"
            shift
            ;;
        --skip-monitoring)
            SKIP_MONITORING="true"
            shift
            ;;
        --kubeconfig)
            KUBECONFIG="$2"
            shift 2
            ;;
        *)
            print_error "Unknown option: $1"
            exit 1
            ;;
    esac
done

# Execute command
case $COMMAND in
    deploy)
        check_prerequisites
        create_namespaces
        apply_configurations
        deploy_infrastructure
        wait_for_infrastructure
        deploy_microservices
        deploy_frontend
        deploy_monitoring
        apply_hpa
        apply_ingress
        wait_for_deployments
        show_status
        print_info "🎉 SearchX deployed successfully!"
        ;;
    status)
        check_prerequisites
        show_status
        ;;
    delete)
        check_prerequisites
        delete_resources
        ;;
    help|*)
        show_help
        ;;
esac