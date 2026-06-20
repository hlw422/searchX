---
name: SearchX企业级分布式全文检索与知识搜索平台开发计划
overview: 开发一个类似Google Search的企业级分布式全文检索与知识搜索平台，采用DDD、Clean Architecture、Hexagonal Architecture、CQRS、Event Sourcing、微服务架构，支持全文搜索、搜索建议、自动补全、拼音搜索、同义词搜索、爬虫系统、文档搜索、CMS系统、推荐系统、AI检索增强、RBAC权限系统、高并发设计、Kubernetes部署、DevOps等15个阶段的完整实现。
design:
  architecture:
    framework: react
    component: shadcn
  styleKeywords:
    - 极简
    - 高级感
    - 科技感
    - Glassmorphism
    - 毛玻璃
    - 深色模式
    - 响应式
    - 微交互动画
  fontSystem:
    fontFamily: Inter
    heading:
      size: 32px
      weight: 700
    subheading:
      size: 24px
      weight: 600
    body:
      size: 16px
      weight: 400
  colorSystem:
    primary:
      - "#0A84FF"
      - "#5E5CE6"
      - "#30D158"
    background:
      - "#000000"
      - "#1C1C1E"
      - "#2C2C2E"
      - "#3A3A3C"
    text:
      - "#FFFFFF"
      - "#F2F2F7"
      - "#8E8E93"
    functional:
      - "#FF453A"
      - "#FF9F0A"
      - "#30D158"
      - "#0A84FF"
todos:
  - id: phase1-requirements
    content: 完成系统需求分析与架构设计文档
    status: completed
  - id: phase2-database
    content: 设计MySQL数据库Schema和迁移脚本
    status: completed
    dependencies:
      - phase1-requirements
  - id: phase3-es-mapping
    content: 设计Elasticsearch索引Mapping和查询DSL
    status: completed
    dependencies:
      - phase1-requirements
  - id: phase4-microservices
    content: 实现微服务基础框架和DDD结构
    status: completed
    dependencies:
      - phase1-requirements
  - id: phase5-api-design
    content: 设计RESTful API和gRPC Proto定义
    status: completed
    dependencies:
      - phase4-microservices
  - id: phase6-go-backend
    content: 实现Go后端核心服务代码
    status: completed
    dependencies:
      - phase5-api-design
  - id: phase7-react-frontend
    content: 实现React用户搜索界面
    status: completed
    dependencies:
      - phase5-api-design
  - id: phase8-admin-ui
    content: 实现Ant Design Pro管理后台
    status: completed
    dependencies:
      - phase5-api-design
  - id: phase9-kafka-sync
    content: 实现Kafka索引同步和事件驱动架构
    status: completed
    dependencies:
      - phase6-go-backend
  - id: phase10-recommend
    content: 实现推荐系统算法和服务
    status: completed
    dependencies:
      - phase6-go-backend
  - id: phase11-ai-search
    content: 实现AI向量检索和RAG问答
    status: completed
    dependencies:
      - phase6-go-backend
  - id: phase12-docker
    content: 创建Docker容器化配置
    status: completed
    dependencies:
      - phase6-go-backend
      - phase7-react-frontend
  - id: phase13-kubernetes
    content: 配置Kubernetes部署和编排
    status: completed
    dependencies:
      - phase12-docker
  - id: phase14-cicd
    content: 设置GitHub Actions CI/CD流水线
    status: completed
    dependencies:
      - phase13-kubernetes
  - id: phase15-optimization
    content: 进行性能优化和压力测试
    status: completed
    dependencies:
      - phase14-cicd
---

## 产品概述

SearchX是一个企业级分布式全文检索与知识搜索平台，类似于Google Search、Elastic Enterprise Search等产品。用于企业知识库搜索、网站搜索、文档搜索、技术文档搜索、内部搜索引擎和AI知识库检索(RAG)。

## 核心功能模块

1. **Query Parser模块**：实现类似Google搜索语法的查询解析器，支持精确匹配、字段限定、排除词等语法
2. **Elasticsearch设计模块**：包含article_index、document_index、user_index等多个索引设计，支持IK分词、拼音分词、自动补全等
3. **搜索功能模块**：全文搜索、搜索建议、自动补全、拼音搜索、同义词搜索
4. **排序系统模块**：BM25默认排序、热度排序、时间排序、个性化排序
5. **爬虫系统模块**：Web Crawler、Sitemap解析、RSS解析、Robots协议、页面解析
6. **文档搜索模块**：支持PDF、Word、Excel、Markdown等文档上传和解析
7. **CMS系统模块**：内容管理、分类管理、标签管理
8. **推荐系统模块**：热门推荐、协同过滤、内容推荐
9. **Analytics分析平台**：搜索词排行、无结果搜索统计、用户点击热力图、搜索转化率
10. **AI检索增强模块**：RAG模式、向量搜索、混合搜索、AI问答
11. **权限系统模块**：RBAC角色权限管理
12. **高并发设计模块**：支持1000万文档、50万用户、QPS 10000+
13. **Kubernetes部署模块**：微服务容器化部署
14. **DevOps模块**：CI/CD流水线、测试、自动部署

## 技术架构要求

- 采用DDD、Clean Architecture、Hexagonal Architecture、CQRS、Event Sourcing、微服务架构
- 后端：Go 1.24+ (Gin、Grpc、Gorm)
- 数据存储：MySQL、Redis、Elasticsearch 8.x
- 消息队列：Kafka
- 对象存储：MinIO
- 监控：Prometheus、Grafana、Jaeger、OpenTelemetry
- 容器化：Docker、Kubernetes
- 前端：React 19 + TypeScript + Vite + TailwindCSS + Shadcn UI
- 管理后台：React + TypeScript + Ant Design Pro

## 视觉设计要求

- 参考Apple、Linear、Notion、Raycast、Arc Browser的设计风格
- 设计关键词：极简、高级感、科技感、沉浸感、Glassmorphism、毛玻璃、大量留白、微交互动画、深色模式、响应式
- 禁止：廉价后台风格、花哨渐变、Bootstrap风格

## 技术栈选择

### 后端技术栈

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

### 前端技术栈

- **用户搜索站**: React 19 + TypeScript + Vite + TailwindCSS + Shadcn UI
- **管理后台**: React + TypeScript + Ant Design Pro
- **状态管理**: Zustand (轻量级状态管理)
- **数据获取**: TanStack Query (服务端状态管理)
- **路由**: React Router v6

## 实施方案

### 架构设计

采用领域驱动设计(DDD)结合六边形架构(Hexagonal Architecture)和整洁架构(Clean Architecture)：

```mermaid
graph TB
    subgraph "表现层 (Presentation Layer)"
        A[API Gateway]
        B[User Search UI]
        C[Admin Dashboard]
    end
    
    subgraph "应用层 (Application Layer)"
        D[Command Handlers]
        E[Query Handlers]
        F[Event Handlers]
    end
    
    subgraph "领域层 (Domain Layer)"
        G[Search Domain]
        H[Content Domain]
        I[User Domain]
        J[Analytics Domain]
    end
    
    subgraph "基础设施层 (Infrastructure Layer)"
        K[MySQL Repository]
        L[Elasticsearch Repository]
        M[Redis Cache]
        N[Kafka Publisher]
        O[MinIO Storage]
    end
    
    A --> D
    A --> E
    D --> G
    E --> G
    G --> K
    G --> L
    G --> M
    D --> N
```

### 微服务拆分

1. **gateway-service**: API网关，路由、限流、认证
2. **user-service**: 用户管理、认证授权、RBAC权限
3. **search-service**: 搜索核心服务，查询解析、搜索执行、排序
4. **index-service**: 索引管理，文档索引、索引同步
5. **crawler-service**: 爬虫服务，网页抓取、内容解析
6. **content-service**: 内容管理服务，CMS功能
7. **recommend-service**: 推荐服务，协同过滤、内容推荐
8. **analytics-service**: 分析服务，统计报表、热力图
9. **ai-service**: AI服务，向量搜索、RAG问答
10. **notification-service**: 通知服务，消息推送

### CQRS模式实现

- **Command**: 写操作，通过Kafka事件异步处理
- **Query**: 读操作，直接从Elasticsearch或Redis读取
- **Event Sourcing**: 关键业务事件持久化到Kafka

## 实施阶段规划

### 第一阶段：系统需求分析与架构设计

- 系统架构设计、微服务划分、数据库设计、API设计

### 第二阶段：核心基础设施搭建

- 项目结构初始化、基础框架搭建、CI/CD流水线

### 第三阶段：搜索核心实现

- Query Parser、Elasticsearch集成、搜索API

### 第四阶段：内容管理与爬虫

- CMS系统、爬虫服务、文档解析

### 第五阶段：推荐与分析系统

- 推荐算法、数据分析、报表系统

### 第六阶段：AI增强功能

- 向量搜索、RAG问答、混合搜索

### 第七阶段：前端界面开发

- 用户搜索界面、管理后台

### 第八阶段：部署与优化

- Docker容器化、Kubernetes部署、性能优化

## 性能优化策略

1. **缓存策略**: Redis热点缓存、本地缓存、查询结果缓存
2. **异步处理**: Kafka异步索引、事件驱动架构
3. **数据库优化**: 读写分离、连接池、批量写入
4. **搜索优化**: ES集群优化、索引分片策略、查询缓存
5. **CDN加速**: 静态资源CDN分发
6. **负载均衡**: Nginx负载均衡、Kubernetes HPA

## 目录结构设计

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

## 设计风格

采用极简、高级感、科技感的现代设计风格，参考Apple、Linear、Notion、Raycast、Arc Browser的设计语言。

## 设计系统

- **布局**: 大量留白，清晰的视觉层次，响应式设计
- **色彩**: 深色模式为主，配合浅色模式，使用深蓝、深灰作为主色调
- **组件**: Glassmorphism毛玻璃效果，柔和阴影，圆角设计
- **交互**: 微交互动画，平滑过渡，即时反馈
- **字体**: 现代无衬线字体，清晰的层次结构

## 页面设计规划

1. **搜索主页**: 沉浸式搜索体验，智能建议，快速结果预览
2. **搜索结果页**: 清晰的结果展示，智能过滤，分页导航
3. **文档详情页**: 内容预览，相关文档推荐，交互式目录
4. **管理后台**: 仪表板、内容管理、用户管理、系统监控
5. **用户中心**: 搜索历史、收藏夹、个性化设置

## Agent Extensions

### code-explorer

- **Purpose**: 在项目开发过程中探索代码结构、搜索实现模式、验证技术方案
- **Expected outcome**: 确保代码实现与架构设计一致，发现最佳实践模式

### skill-creator

- **Purpose**: 创建自定义技能，封装SearchX项目特有的工作流和工具集成
- **Expected outcome**: 创建可重用的技能，提高开发效率