# SearchX Makefile

# 变量定义
APP_NAME = searchx
VERSION = $(shell git describe --tags --always --dirty)
BUILD_TIME = $(shell date -u '+%Y-%m-%dT%H:%M:%SZ')
GO_VERSION = $(shell go version | awk '{print $$3}')

# Go参数
GOPATH = $(shell go env GOPATH)
GOBIN = $(GOPATH)/bin
GOMOD = go mod
GOBUILD = go build
GOTEST = go test
GOVET = go vet
GOLINT = golangci-lint

# 颜色定义
GREEN = \033[0;32m
RED = \033[0;31m
YELLOW = \033[0;33m
NC = \033[0m # No Color

# 默认目标
.PHONY: all
all: clean lint test build

# 清理
.PHONY: clean
clean:
	@echo "$(GREEN)Cleaning build artifacts...$(NC)"
	@rm -rf bin/
	@rm -rf dist/
	@rm -rf coverage/
	@rm -rf tmp/

# 依赖下载
.PHONY: deps
deps:
	@echo "$(GREEN)Downloading dependencies...$(NC)"
	$(GOMOD) download
	$(GOMOD) tidy

# 代码检查
.PHONY: lint
lint:
	@echo "$(GREEN)Running linter...$(NC)"
	$(GOLINT) run --timeout 5m

# 代码格式化
.PHONY: fmt
fmt:
	@echo "$(GREEN)Formatting code...$(NC)"
	gofmt -w .
	goimports -w .

# 单元测试
.PHONY: test
test:
	@echo "$(GREEN)Running unit tests...$(NC)"
	$(GOTEST) -v -race -coverprofile=coverage/unit.out ./...

# 集成测试
.PHONY: test-integration
test-integration:
	@echo "$(GREEN)Running integration tests...$(NC)"
	$(GOTEST) -v -race -tags=integration -coverprofile=coverage/integration.out ./...

# E2E测试
.PHONY: test-e2e
test-e2e:
	@echo "$(GREEN)Running E2E tests...$(NC)"
	$(GOTEST) -v -race -tags=e2e -coverprofile=coverage/e2e.out ./...

# 测试覆盖率
.PHONY: coverage
coverage: test
	@echo "$(GREEN)Generating coverage report...$(NC)"
	@mkdir -p coverage
	go tool cover -html=coverage/unit.out -o coverage/unit.html
	go tool cover -func=coverage/unit.out

# 构建所有服务
.PHONY: build
build: build-gateway build-user-service build-search-service build-index-service build-crawler-service build-content-service build-recommend-service build-analytics-service build-ai-service

# 构建网关服务
.PHONY: build-gateway
build-gateway:
	@echo "$(GREEN)Building gateway service...$(NC)"
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 $(GOBUILD) -ldflags "-s -w -X main.version=$(VERSION) -X main.buildTime=$(BUILD_TIME)" -o bin/gateway cmd/gateway/main.go

# 构建用户服务
.PHONY: build-user-service
build-user-service:
	@echo "$(GREEN)Building user service...$(NC)"
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 $(GOBUILD) -ldflags "-s -w -X main.version=$(VERSION) -X main.buildTime=$(BUILD_TIME)" -o bin/user-service cmd/user-service/main.go

# 构建搜索服务
.PHONY: build-search-service
build-search-service:
	@echo "$(GREEN)Building search service...$(NC)"
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 $(GOBUILD) -ldflags "-s -w -X main.version=$(VERSION) -X main.buildTime=$(BUILD_TIME)" -o bin/search-service cmd/search-service/main.go

# 构建索引服务
.PHONY: build-index-service
build-index-service:
	@echo "$(GREEN)Building index service...$(NC)"
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 $(GOBUILD) -ldflags "-s -w -X main.version=$(VERSION) -X main.buildTime=$(BUILD_TIME)" -o bin/index-service cmd/index-service/main.go

# 构建爬虫服务
.PHONY: build-crawler-service
build-crawler-service:
	@echo "$(GREEN)Building crawler service...$(NC)"
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 $(GOBUILD) -ldflags "-s -w -X main.version=$(VERSION) -X main.buildTime=$(BUILD_TIME)" -o bin/crawler-service cmd/crawler-service/main.go

# 构建内容服务
.PHONY: build-content-service
build-content-service:
	@echo "$(GREEN)Building content service...$(NC)"
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 $(GOBUILD) -ldflags "-s -w -X main.version=$(VERSION) -X main.buildTime=$(BUILD_TIME)" -o bin/content-service cmd/content-service/main.go

# 构建推荐服务
.PHONY: build-recommend-service
build-recommend-service:
	@echo "$(GREEN)Building recommend service...$(NC)"
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 $(GOBUILD) -ldflags "-s -w -X main.version=$(VERSION) -X main.buildTime=$(BUILD_TIME)" -o bin/recommend-service cmd/recommend-service/main.go

# 构建分析服务
.PHONY: build-analytics-service
build-analytics-service:
	@echo "$(GREEN)Building analytics service...$(NC)"
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 $(GOBUILD) -ldflags "-s -w -X main.version=$(VERSION) -X main.buildTime=$(BUILD_TIME)" -o bin/analytics-service cmd/analytics-service/main.go

# 构建AI服务
.PHONY: build-ai-service
build-ai-service:
	@echo "$(GREEN)Building AI service...$(NC)"
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 $(GOBUILD) -ldflags "-s -w -X main.version=$(VERSION) -X main.buildTime=$(BUILD_TIME)" -o bin/ai-service cmd/ai-service/main.go

# 运行网关服务
.PHONY: run-gateway
run-gateway:
	@echo "$(GREEN)Running gateway service...$(NC)"
	go run cmd/gateway/main.go

# 运行用户服务
.PHONY: run-user-service
run-user-service:
	@echo "$(GREEN)Running user service...$(NC)"
	go run cmd/user-service/main.go

# 运行搜索服务
.PHONY: run-search-service
run-search-service:
	@echo "$(GREEN)Running search service...$(NC)"
	go run cmd/search-service/main.go

# 运行索引服务
.PHONY: run-index-service
run-index-service:
	@echo "$(GREEN)Running index service...$(NC)"
	go run cmd/index-service/main.go

# 运行爬虫服务
.PHONY: run-crawler-service
run-crawler-service:
	@echo "$(GREEN)Running crawler service...$(NC)"
	go run cmd/crawler-service/main.go

# 运行内容服务
.PHONY: run-content-service
run-content-service:
	@echo "$(GREEN)Running content service...$(NC)"
	go run cmd/content-service/main.go

# 运行推荐服务
.PHONY: run-recommend-service
run-recommend-service:
	@echo "$(GREEN)Running recommend service...$(NC)"
	go run cmd/recommend-service/main.go

# 运行分析服务
.PHONY: run-analytics-service
run-analytics-service:
	@echo "$(GREEN)Running analytics service...$(NC)"
	go run cmd/analytics-service/main.go

# 运行AI服务
.PHONY: run-ai-service
run-ai-service:
	@echo "$(GREEN)Running AI service...$(NC)"
	go run cmd/ai-service/main.go

# 运行所有服务
.PHONY: run-all
run-all:
	@echo "$(GREEN)Running all services...$(NC)"
	docker-compose up -d

# 停止所有服务
.PHONY: stop-all
stop-all:
	@echo "$(GREEN)Stopping all services...$(NC)"
	docker-compose down

# 生成Proto文件
.PHONY: proto
proto:
	@echo "$(GREEN)Generating Proto files...$(NC)"
	protoc --go_out=. --go_opt=paths=source_relative \
		--go-grpc_out=. --go-grpc_opt=paths=source_relative \
		--grpc-gateway_out=. --grpc-gateway_opt=paths=source_relative \
		api/proto/*.proto

# 生成Swagger文档
.PHONY: swagger
swagger:
	@echo "$(GREEN)Generating Swagger docs...$(NC)"
	swag init -g cmd/gateway/main.go -o api/openapi

# 数据库迁移
.PHONY: migrate
migrate:
	@echo "$(GREEN)Running database migrations...$(NC)"
	go run scripts/migrate/main.go

# 数据库回滚
.PHONY: migrate-rollback
migrate-rollback:
	@echo "$(GREEN)Rolling back database migrations...$(NC)"
	go run scripts/migrate/main.go rollback

# 生成密钥
.PHONY: generate-keys
generate-keys:
	@echo "$(GREEN)Generating JWT keys...$(NC)"
	openssl genrsa -out keys/private.pem 2048
	openssl rsa -in keys/private.pem -pubout -out keys/public.pem

# Docker构建
.PHONY: docker-build
docker-build:
	@echo "$(GREEN)Building Docker images...$(NC)"
	docker-compose build

# Docker推送
.PHONY: docker-push
docker-push:
	@echo "$(GREEN)Pushing Docker images...$(NC)"
	docker-compose push

# Kubernetes部署
.PHONY: k8s-deploy
k8s-deploy:
	@echo "$(GREEN)Deploying to Kubernetes...$(NC)"
	kubectl apply -f deployments/kubernetes/

# Kubernetes删除
.PHONY: k8s-delete
k8s-delete:
	@echo "$(GREEN)Deleting from Kubernetes...$(NC)"
	kubectl delete -f deployments/kubernetes/

# 查看日志
.PHONY: logs
logs:
	@echo "$(GREEN)Viewing logs...$(NC)"
	docker-compose logs -f

# 查看服务状态
.PHONY: status
status:
	@echo "$(GREEN)Checking service status...$(NC)"
	docker-compose ps

# 性能测试
.PHONY: bench
bench:
	@echo "$(GREEN)Running benchmarks...$(NC)"
	$(GOTEST) -bench=. -benchmem ./...

# 帮助
.PHONY: help
help:
	@echo "$(GREEN)SearchX Makefile$(NC)"
	@echo ""
	@echo "$(YELLOW)Usage:$(NC)"
	@echo "  make [target]"
	@echo ""
	@echo "$(YELLOW)Targets:$(NC)"
	@echo "  all                 - Clean, lint, test and build"
	@echo "  clean               - Clean build artifacts"
	@echo "  deps                - Download dependencies"
	@echo "  lint                - Run linter"
	@echo "  fmt                 - Format code"
	@echo "  test                - Run unit tests"
	@echo "  test-integration    - Run integration tests"
	@echo "  test-e2e            - Run E2E tests"
	@echo "  coverage            - Generate test coverage report"
	@echo "  build               - Build all services"
	@echo "  build-gateway       - Build gateway service"
	@echo "  build-user-service  - Build user service"
	@echo "  build-search-service - Build search service"
	@echo "  build-index-service - Build index service"
	@echo "  build-crawler-service - Build crawler service"
	@echo "  build-content-service - Build content service"
	@echo "  build-recommend-service - Build recommend service"
	@echo "  build-analytics-service - Build analytics service"
	@echo "  build-ai-service    - Build AI service"
	@echo "  run-gateway         - Run gateway service"
	@echo "  run-user-service    - Run user service"
	@echo "  run-search-service  - Run search service"
	@echo "  run-index-service   - Run index service"
	@echo "  run-crawler-service - Run crawler service"
	@echo "  run-content-service - Run content service"
	@echo "  run-recommend-service - Run recommend service"
	@echo "  run-analytics-service - Run analytics service"
	@echo "  run-ai-service      - Run AI service"
	@echo "  run-all             - Run all services with Docker"
	@echo "  stop-all            - Stop all services"
	@echo "  proto               - Generate Proto files"
	@echo "  swagger             - Generate Swagger docs"
	@echo "  migrate             - Run database migrations"
	@echo "  migrate-rollback    - Rollback database migrations"
	@echo "  generate-keys       - Generate JWT keys"
	@echo "  docker-build        - Build Docker images"
	@echo "  docker-push         - Push Docker images"
	@echo "  k8s-deploy          - Deploy to Kubernetes"
	@echo "  k8s-delete          - Delete from Kubernetes"
	@echo "  logs                - View logs"
	@echo "  status              - Check service status"
	@echo "  bench               - Run benchmarks"
	@echo "  help                - Show this help"