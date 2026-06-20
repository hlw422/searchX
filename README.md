# SearchX - 企业级分布式全文检索与知识搜索平台

## 项目概述

SearchX是一个企业级分布式全文检索与知识搜索平台，类似于Google Search、Elastic Enterprise Search等产品。用于企业知识库搜索、网站搜索、文档搜索、技术文档搜索、内部搜索引擎和AI知识库检索(RAG)。

## 核心功能

- **全文搜索**: 支持Match、Multi Match、Term、Phrase、Prefix、Wildcard、Regexp、Fuzzy等查询
- **搜索建议**: 类似Google的搜索建议功能
- **自动补全**: 基于Completion Suggester的自动补全
- **拼音搜索**: 支持拼音、首字母搜索
- **同义词搜索**: 支持同义词扩展
- **排序系统**: BM25默认排序、热度排序、时间排序、个性化排序
- **爬虫系统**: Web Crawler、Sitemap解析、RSS解析、Robots协议
- **文档搜索**: 支持PDF、Word、Excel、Markdown等文档上传和解析
- **CMS系统**: 内容管理、分类管理、标签管理
- **推荐系统**: 热门推荐、协同过滤、内容推荐
- **AI检索增强**: RAG模式、向量搜索、混合搜索、AI问答
- **RBAC权限系统**: 角色权限管理
- **高并发设计**: 支持1000万文档、50万用户、QPS 10000+

## 技术架构

采用DDD、Clean Architecture、Hexagonal Architecture、CQRS、Event Sourcing、微服务架构。

### 技术栈

#### 后端
- **主语言**: Go 1.24+
- **Web框架**: Gin (HTTP REST API)
- **RPC框架**: gRPC (微服务间通信)
- **ORM**: GORM (数据库操作)
- **数据库**: MySQL 8.0 (关系型数据)
- **缓存**: Redis 7.x (热点缓存、会话存储)
- **搜索引擎**: Elasticsearch 8.x (全文搜索、向量搜索)
- **消息队列**: Apache Kafka 3.x (事件驱动、异步索引)
- **对象存储**: MinIO (文档、图片存储)
- **监控**: Prometheus + Grafana (指标监控)
- **分布式追踪**: Jaeger + OpenTelemetry (链路追踪)
- **容器化**: Docker + Kubernetes

#### 前端
- **用户搜索站**: React 19 + TypeScript + Vite + TailwindCSS + Shadcn UI
- **管理后台**: React + TypeScript + Ant Design Pro
- **状态管理**: Zustand (轻量级状态管理)
- **数据获取**: TanStack Query (服务端状态管理)
- **路由**: React Router v6

## 项目结构

```
searchx/
├── cmd/                          # 各服务入口
│   ├── gateway/
│   ├── user-service/
│   ├── search-service/
│   ├── index-service/
│   ├── crawler-service/
│   ├── content-service/
│   ├── recommend-service/
│   ├── analytics-service/
│   └── ai-service/
├── internal/                     # 内部实现
│   ├── domain/                   # 领域层
│   │   ├── search/
│   │   ├── content/
│   │   ├── user/
│   │   └── analytics/
│   ├── application/              # 应用层
│   │   ├── command/
│   │   ├── query/
│   │   └── event/
│   ├── infrastructure/           # 基础设施层
│   │   ├── persistence/
│   │   ├── cache/
│   │   ├── search/
│   │   ├── message/
│   │   └── storage/
│   └── interfaces/               # 接口层
│       ├── http/
│       ├── grpc/
│       └── dto/
├── pkg/                          # 公共包
│   ├── config/
│   ├── logger/
│   ├── middleware/
│   ├── utils/
│   └── errors/
├── api/                          # API定义
│   ├── proto/                    # gRPC proto文件
│   └── openapi/                  # OpenAPI规范
├── migrations/                   # 数据库迁移
├── deployments/                  # 部署配置
│   ├── docker/
│   ├── kubernetes/
│   └── terraform/
├── scripts/                      # 脚本工具
├── test/                         # 测试代码
├── frontend/                     # 前端项目
│   ├── search-ui/                # 用户搜索界面
│   └── admin-ui/                 # 管理后台
└── docs/                         # 项目文档
```

## 快速开始

### 环境要求

- Go 1.24+
- Node.js 18+
- Docker 20.10+
- Kubernetes 1.24+
- MySQL 8.0
- Redis 7.x
- Elasticsearch 8.x
- Apache Kafka 3.x
- MinIO

### 安装步骤

1. 克隆项目
```bash
git clone https://github.com/your-org/searchx.git
cd searchx
```

2. 安装依赖
```bash
go mod download
```

3. 配置环境
```bash
cp config.example.yaml config.yaml
# 编辑配置文件
```

4. 启动服务
```bash
# 启动所有服务
docker-compose up -d

# 或单独启动各个服务
go run cmd/gateway/main.go
go run cmd/user-service/main.go
go run cmd/search-service/main.go
```

5. 启动前端
```bash
cd frontend/search-ui
npm install
npm run dev
```

## 开发指南

### 代码规范

- 遵循Go官方代码规范
- 使用golangci-lint进行代码检查
- 使用pre-commit hooks进行代码格式化

### 测试

```bash
# 运行单元测试
go test ./...

# 运行集成测试
go test -tags=integration ./...

# 运行E2E测试
go test -tags=e2e ./...
```

### 部署

```bash
# Docker部署
docker-compose up -d

# Kubernetes部署
kubectl apply -f deployments/kubernetes/
```

## 监控与日志

- **Prometheus**: 指标监控
- **Grafana**: 监控面板
- **Jaeger**: 分布式追踪
- **ELK**: 日志收集与分析

## 贡献指南

1. Fork项目
2. 创建功能分支 (`git checkout -b feature/AmazingFeature`)
3. 提交更改 (`git commit -m 'Add some AmazingFeature'`)
4. 推送到分支 (`git push origin feature/AmazingFeature`)
5. 创建Pull Request

## 许可证

本项目采用MIT许可证 - 查看 [LICENSE](LICENSE) 文件了解详情

## 联系方式

- 项目维护者: SearchX Team
- 邮箱: searchx@example.com
- 项目链接: https://github.com/your-org/searchx