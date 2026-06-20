# SearchX - 企业级分布式全文检索与知识搜索平台

[![Go Version](https://img.shields.io/badge/Go-1.24+-00ADD8?style=flat&logo=go)](https://golang.org)
[![Docker](https://img.shields.io/badge/Docker-20.10+-2496ED?style=flat&logo=docker)](https://www.docker.com)
[![License](https://img.shields.io/badge/License-MIT-green)](LICENSE)

SearchX 是一个企业级分布式全文检索与知识搜索平台，类似于 Google Search、Elastic Enterprise Search 等产品。适用于企业知识库搜索、网站搜索、文档搜索、技术文档搜索、内部搜索引擎和 AI 知识库检索（RAG）场景。

## 核心功能

- **全文搜索**: 支持 Match、Multi Match、Term、Phrase、Prefix、Wildcard、Regexp、Fuzzy 等多种查询方式
- **搜索建议**: 类似 Google 的搜索建议功能
- **自动补全**: 基于 Completion Suggester 的智能自动补全
- **拼音搜索**: 支持拼音、首字母搜索
- **同义词搜索**: 支持同义词扩展查询
- **排序系统**: BM25 默认排序、热度排序、时间排序、个性化排序
- **爬虫系统**: Web Crawler、Sitemap 解析、RSS 解析、Robots 协议支持
- **文档搜索**: 支持 PDF、Word、Excel、Markdown 等文档上传和解析
- **CMS 系统**: 内容管理、分类管理、标签管理
- **推荐系统**: 热门推荐、协同过滤、内容推荐
- **AI 检索增强**: RAG 模式、向量搜索、混合搜索、AI 问答
- **RBAC 权限系统**: 基于角色的权限管理
- **高并发设计**: 支持 1000 万文档、50 万用户、QPS 10000+

## 技术架构

采用 DDD（领域驱动设计）、Clean Architecture（整洁架构）、Hexagonal Architecture（六边形架构）、CQRS（命令查询职责分离）、Event Sourcing（事件溯源）和微服务架构。

### 技术栈

#### 后端

| 组件 | 技术 | 说明 |
|------|------|------|
| 主语言 | Go 1.24+ | 高性能、并发友好 |
| Web 框架 | Gin | HTTP REST API |
| RPC 框架 | gRPC | 微服务间通信 |
| ORM | GORM | 数据库操作 |
| 数据库 | MySQL 8.0 | 关系型数据存储 |
| 缓存 | Redis 7.x | 热点缓存、会话存储 |
| 搜索引擎 | Elasticsearch 8.x | 全文搜索、向量搜索 |
| 消息队列 | Apache Kafka 3.x | 事件驱动、异步索引 |
| 对象存储 | MinIO | 文档、图片存储 |
| 监控 | Prometheus + Grafana | 指标监控 |
| 分布式追踪 | Jaeger + OpenTelemetry | 链路追踪 |
| 容器化 | Docker + Kubernetes | 容器编排 |

#### 前端

| 组件 | 技术 | 说明 |
|------|------|------|
| 用户搜索站 | React 19 + TypeScript + Vite + TailwindCSS + Shadcn UI | 现代化搜索界面 |
| 管理后台 | React + TypeScript + Ant Design Pro | 后台管理系统 |
| 状态管理 | Zustand | 轻量级状态管理 |
| 数据获取 | TanStack Query | 服务端状态管理 |
| 路由 | React Router v6 | 客户端路由 |

## 项目结构

```
searchx/
├── cmd/                          # 各服务入口
│   ├── gateway/                  # API 网关服务
│   ├── user-service/             # 用户服务
│   ├── search-service/           # 搜索服务
│   ├── index-service/            # 索引服务
│   ├── crawler-service/          # 爬虫服务
│   ├── content-service/          # 内容服务
│   ├── recommend-service/        # 推荐服务
│   ├── analytics-service/        # 分析服务
│   └── ai-service/               # AI 服务
├── internal/                     # 内部实现（不对外暴露）
│   ├── domain/                   # 领域层（业务实体和规则）
│   ├── application/              # 应用层（用例编排）
│   ├── infrastructure/           # 基础设施层（技术实现）
│   └── interfaces/               # 接口层（HTTP/gRPC 处理器）
├── pkg/                          # 公共包（可复用组件）
├── api/                          # API 定义（Proto/OpenAPI）
├── migrations/                   # 数据库迁移脚本
├── deployments/                  # 部署配置
│   ├── kubernetes/               # K8s 配置
│   ├── grafana/                  # Grafana 仪表板
│   └── prometheus/               # Prometheus 配置
├── scripts/                      # 工具脚本
├── test/                         # 测试代码
├── frontend/                     # 前端项目
│   ├── search-ui/                # 用户搜索界面
│   └── admin-ui/                 # 管理后台
├── docs/                         # 项目文档
├── Dockerfile                    # Docker 多阶段构建文件
├── docker-compose.yml            # Docker Compose 编排文件
├── docker-compose.override.yml   # 本地开发覆盖配置
├── Makefile                      # 构建命令
└── config.example.yaml           # 配置文件示例
```

## 快速开始

### 环境要求

- **Go**: 1.24+
- **Node.js**: 18+（前端开发）
- **Docker**: 20.10+
- **Docker Compose**: v2.0+
- **Git**: 2.30+

### 方式一：Docker Compose 部署（推荐）

这是最简单的部署方式，一键启动所有服务。

```bash
# 1. 克隆项目
git clone https://github.com/hlw422/searchX.git
cd searchX

# 2. 启动所有服务
docker compose up -d

# 3. 查看服务状态
docker compose ps

# 4. 查看日志
docker compose logs -f [service-name]
```

**服务访问地址：**

| 服务 | 地址 | 说明 |
|------|------|------|
| 搜索 UI | http://localhost:13000 | 用户搜索界面 |
| 管理后台 | http://localhost:13001 | 管理员后台 |
| API 网关 | http://localhost:18080 | REST API 入口 |
| gRPC 网关 | localhost:50050 | gRPC 入口 |
| Grafana | http://localhost:13002 | 监控面板（admin/admin） |
| Prometheus | http://localhost:9090 | 指标监控 |
| Elasticsearch | http://localhost:9200 | 搜索引擎 |
| MinIO 控制台 | http://localhost:9001 | 对象存储（minioadmin/minioadmin） |

**默认端口映射：**

| 服务 | 容器端口 | 主机端口 |
|------|----------|----------|
| MySQL | 3306 | 13306 |
| Redis | 6379 | 16379 |
| Elasticsearch | 9200 | 9200 |
| Kafka | 9092 | 9092 |
| MinIO | 9000/9001 | 9000/9001 |
| Gateway | 8080 | 18080 |
| User Service | 8081 | 8081 |
| Search Service | 8082 | 8082 |
| Index Service | 8083 | 8083 |
| Crawler Service | 8084 | 8084 |
| Content Service | 8085 | 8085 |
| Recommend Service | 8086 | 8086 |
| Analytics Service | 8087 | 8087 |
| AI Service | 8088 | 8088 |

### 方式二：本地开发

#### 后端开发

```bash
# 1. 安装 Go 依赖
go mod download

# 2. 复制配置文件
cp config.example.yaml config.yaml
# 编辑 config.yaml 配置数据库连接等信息

# 3. 启动基础设施（MySQL、Redis、ES、Kafka）
docker compose up -d mysql redis elasticsearch kafka zookeeper minio

# 4. 运行数据库迁移
mysql -h 127.0.0.1 -P 13306 -u searchx -psearchx123 searchx < migrations/001_initial_schema.sql

# 5. 启动各个服务
go run cmd/gateway/main.go
go run cmd/user-service/main.go
go run cmd/search-service/main.go
# ... 其他服务
```

#### 前端开发

```bash
# 搜索 UI
cd frontend/search-ui
npm install
npm run dev
# 访问 http://localhost:5173

# 管理后台
cd frontend/admin-ui
npm install
npm run dev
# 访问 http://localhost:5174
```

### 方式三：Kubernetes 部署

```bash
# 1. 创建命名空间
kubectl apply -f deployments/kubernetes/00-namespace.yaml

# 2. 创建配置和密钥
kubectl apply -f deployments/kubernetes/01-configmap.yaml
kubectl apply -f deployments/kubernetes/02-secrets.yaml

# 3. 部署基础设施
kubectl apply -f deployments/kubernetes/10-mysql.yaml
kubectl apply -f deployments/kubernetes/11-redis.yaml
kubectl apply -f deployments/kubernetes/12-elasticsearch.yaml
kubectl apply -f deployments/kubernetes/13-kafka.yaml

# 4. 部署应用服务
kubectl apply -f deployments/kubernetes/20-gateway.yaml
kubectl apply -f deployments/kubernetes/21-user-service.yaml
# ... 其他服务

# 5. 查看部署状态
kubectl get pods -n searchx
```

## 配置说明

### 环境变量

创建 `.env` 文件或设置环境变量：

```bash
# MySQL
MYSQL_ROOT_PASSWORD=password
MYSQL_DATABASE=searchx
MYSQL_USER=searchx
MYSQL_PASSWORD=searchx123

# Redis
REDIS_PASSWORD=

# Elasticsearch
ES_PORT=9200

# Kafka
KAFKA_PORT=9092
```

### 配置文件

项目使用 YAML 格式的配置文件：

- `config.example.yaml` - 配置示例文件
- `config.docker.yaml` - Docker 环境配置
- `config.yaml` - 本地开发配置（需自行创建）

主要配置项：

```yaml
server:
  gateway:
    host: "0.0.0.0"
    port: 8080
    mode: "release"

database:
  mysql:
    host: "localhost"
    port: 3306
    username: "searchx"
    password: "searchx123"
    database: "searchx"

  redis:
    host: "localhost"
    port: 6379
    password: ""
    db: 0

  elasticsearch:
    addresses:
      - "http://localhost:9200"

  kafka:
    brokers:
      - "localhost:9092"
    group_id: "searchx-group"

jwt:
  secret: "your-secret-key"
  access_token_ttl: 15m
  refresh_token_ttl: 168h
```

## API 文档

### REST API

API 网关地址：`http://localhost:18080`

主要 API 端点：

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | /api/v1/auth/login | 用户登录 |
| POST | /api/v1/auth/register | 用户注册 |
| GET | /api/v1/search | 搜索查询 |
| POST | /api/v1/search/suggest | 搜索建议 |
| GET | /api/v1/content/:id | 获取内容详情 |
| POST | /api/v1/content | 创建内容 |
| PUT | /api/v1/content/:id | 更新内容 |
| DELETE | /api/v1/content/:id | 删除内容 |
| GET | /api/v1/recommend/hot | 热门推荐 |
| GET | /api/v1/recommend/personal | 个性化推荐 |

### gRPC API

gRPC 网关地址：`localhost:50050`

Proto 文件定义：`api/proto/`

### OpenAPI 规范

OpenAPI 规范文件：`api/openapi/searchx.yaml`

## 监控与日志

### Prometheus + Grafana

- **Prometheus**: http://localhost:9090 - 指标数据收集
- **Grafana**: http://localhost:13002 - 监控仪表板
  - 用户名：`admin`
  - 密码：`admin`

Grafana 预置了 SearchX 专用仪表板，包含：
- 服务请求量、响应时间、错误率
- Elasticsearch 集群状态、索引性能
- Kafka 消息吞吐量、消费者延迟
- MySQL 连接池、查询性能
- Redis 命中率、内存使用

### 日志查看

```bash
# 查看所有服务日志
docker compose logs -f

# 查看特定服务日志
docker compose logs -f gateway
docker compose logs -f search-service

# 查看最近 100 行日志
docker compose logs --tail=100 gateway
```

日志文件位置：`./logs/` 目录

## 开发指南

### 代码规范

- 遵循 [Go 官方代码规范](https://go.dev/doc/effective_go)
- 使用 `golangci-lint` 进行代码检查
- 使用 `gofmt` 或 `goimports` 格式化代码

```bash
# 安装 golangci-lint
go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest

# 运行代码检查
golangci-lint run

# 格式化代码
goimports -w .
```

### 测试

```bash
# 运行所有单元测试
go test ./...

# 运行特定包的测试
go test ./internal/domain/search/...

# 运行带覆盖率的测试
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out

# 运行集成测试
go test -tags=integration ./...

# 运行 E2E 测试
go test -tags=e2e ./...
```

### 构建

```bash
# 使用 Makefile
make build          # 构建所有服务
make test           # 运行测试
make lint           # 代码检查
make docker-build   # 构建 Docker 镜像

# 手动构建单个服务
go build -o bin/gateway cmd/gateway/main.go

# 构建 Docker 镜像
docker build --build-arg SERVICE_NAME=gateway -t searchx-gateway .
```

### 数据库迁移

```bash
# 执行迁移
mysql -h 127.0.0.1 -P 13306 -u searchx -psearchx123 searchx < migrations/001_initial_schema.sql

# 按顺序执行所有迁移
for f in migrations/*.sql; do
  mysql -h 127.0.0.1 -P 13306 -u searchx -psearchx123 searchx < "$f"
done
```

## 常见问题

### 1. 服务启动失败

**问题**：服务启动后立即退出

**解决方案**：
```bash
# 查看服务日志
docker compose logs [service-name]

# 检查依赖服务是否健康
docker compose ps

# 重启服务
docker compose restart [service-name]
```

### 2. Kafka 连接失败

**问题**：Kafka broker 连接超时

**解决方案**：
```bash
# 检查 Kafka 状态
docker compose logs kafka

# 重启 Kafka 集群
docker compose down -v
docker compose up -d kafka zookeeper
```

### 3. Elasticsearch 索引问题

**问题**：搜索无结果或索引创建失败

**解决方案**：
```bash
# 检查 ES 集群状态
curl http://localhost:9200/_cluster/health?pretty

# 查看索引列表
curl http://localhost:9200/_cat/indices?v

# 重建索引
curl -X DELETE http://localhost:9200/searchx
```

### 4. 前端构建失败

**问题**：npm install 或 npm run build 失败

**解决方案**：
```bash
# 清除缓存
rm -rf node_modules package-lock.json
npm cache clean --force

# 重新安装
npm install

# 如果使用 Docker 构建
docker compose build --no-cache search-ui
```

### 5. 端口冲突

**问题**：端口已被占用

**解决方案**：
```bash
# 查看端口占用
netstat -ano | findstr :3306  # Windows
lsof -i :3306                 # Linux/Mac

# 修改 docker-compose.override.yml 中的端口映射
# 例如将 13306 改为 23306
```

## 性能优化

### Elasticsearch 优化

```json
// 索引设置优化
{
  "settings": {
    "number_of_shards": 3,
    "number_of_replicas": 1,
    "refresh_interval": "30s",
    "translog.durability": "async"
  }
}
```

### MySQL 优化

```yaml
database:
  mysql:
    max_idle_conns: 10
    max_open_conns: 100
    conn_max_lifetime: 3600
```

### Redis 优化

```yaml
database:
  redis:
    pool_size: 100
    min_idle_conns: 10
    dial_timeout: 5s
    read_timeout: 3s
    write_timeout: 3s
```

## 贡献指南

欢迎贡献代码！请遵循以下步骤：

1. **Fork 项目**
2. **创建功能分支**: `git checkout -b feature/AmazingFeature`
3. **提交更改**: `git commit -m 'Add some AmazingFeature'`
4. **推送到分支**: `git push origin feature/AmazingFeature`
5. **创建 Pull Request**

### 提交规范

使用 [Conventional Commits](https://www.conventionalcommits.org/) 规范：

```
<type>(<scope>): <subject>

feat(search): 添加拼音搜索支持
fix(gateway): 修复认证中间件 bug
docs(readme): 更新部署文档
refactor(domain): 重构搜索领域模型
test(search): 添加搜索服务单元测试
```

### 代码审查

- 所有 PR 需要至少 1 个 reviewer 批准
- CI/CD 流水线必须通过
- 代码覆盖率不能下降

## 许可证

本项目采用 MIT 许可证 - 查看 [LICENSE](LICENSE) 文件了解详情

## 联系方式

- **项目维护者**: SearchX Team
- **GitHub**: https://github.com/hlw422/searchX
- **邮箱**: hlw422@126.com
- **问题反馈**: [GitHub Issues](https://github.com/hlw422/searchX/issues)

## 致谢

感谢以下开源项目：

- [Elasticsearch](https://www.elastic.co/elasticsearch/) - 搜索引擎
- [Apache Kafka](https://kafka.apache.org/) - 消息队列
- [Gin](https://github.com/gin-gonic/gin) - Web 框架
- [gRPC](https://grpc.io/) - RPC 框架
- [React](https://react.dev/) - 前端框架
- [Shadcn UI](https://ui.shadcn.com/) - UI 组件库
- [Ant Design](https://ant.design/) - 企业级 UI 组件库
