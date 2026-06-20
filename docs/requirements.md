# SearchX 系统需求分析与架构设计文档

## 1. 系统概述

### 1.1 项目背景

SearchX是一个企业级分布式全文检索与知识搜索平台，旨在为企业提供高效、智能的搜索服务。系统支持多种数据源接入，包括网页、文档、知识库等，并提供全文搜索、智能推荐、AI问答等功能。

### 1.2 系统目标

1. **高性能**: 支持1000万文档，50万用户，QPS 10000+，TPS 3000+
2. **高可用**: 99.9%可用性，支持故障自动转移
3. **可扩展**: 支持水平扩展，微服务架构
4. **智能化**: 集成AI能力，支持语义搜索、智能问答
5. **安全性**: RBAC权限管理，数据加密，审计日志

### 1.3 用户角色

| 角色 | 描述 | 权限 |
|------|------|------|
| SuperAdmin | 超级管理员 | 所有权限 |
| Admin | 管理员 | 用户管理、内容管理、系统配置 |
| Editor | 编辑 | 内容创建、编辑、发布 |
| User | 普通用户 | 搜索、浏览、收藏 |
| Guest | 访客 | 只读搜索 |

## 2. 功能需求

### 2.1 搜索核心模块

#### 2.1.1 Query Parser

实现类似Google搜索语法的查询解析器：

**支持语法**:
- `golang` - 简单搜索
- `golang tutorial` - 多词搜索
- `"golang gin"` - 精确匹配
- `site:github.com golang` - 站点限定
- `author:张三` - 作者限定
- `tag:go` - 标签限定
- `type:pdf` - 类型限定
- `before:2026-01-01` - 时间范围
- `after:2025-01-01` - 时间范围
- `-gin` - 排除词

**解析器组件**:
1. **Lexer**: 词法分析器，将查询字符串转换为token流
2. **Parser**: 语法分析器，将token流转换为AST
3. **AST**: 抽象语法树，表示查询结构
4. **QueryBuilder**: 查询构建器，将AST转换为Elasticsearch DSL

#### 2.1.2 Elasticsearch设计

**索引设计**:
- `article_index` - 文章索引
- `document_index` - 文档索引
- `user_index` - 用户索引
- `wiki_index` - Wiki索引
- `code_index` - 代码索引

**Mapping设计**:
```json
{
  "title": {
    "type": "text",
    "analyzer": "ik_max_word",
    "search_analyzer": "ik_smart"
  },
  "content": {
    "type": "text",
    "analyzer": "ik_max_word",
    "search_analyzer": "ik_smart"
  },
  "summary": {
    "type": "text",
    "analyzer": "ik_max_word",
    "search_analyzer": "ik_smart"
  },
  "tags": {
    "type": "keyword"
  },
  "author": {
    "type": "keyword"
  },
  "category": {
    "type": "keyword"
  },
  "createdAt": {
    "type": "date"
  },
  "updatedAt": {
    "type": "date"
  }
}
```

**分词器支持**:
- IK分词器 - 中文分词
- 拼音分词器 - 拼音搜索
- Edge NGram - 前缀搜索
- Completion Suggester - 自动补全
- 同义词分词器 - 同义词扩展
- Search As You Type - 即时搜索

#### 2.1.3 搜索功能

**全文搜索**:
- Match - 匹配查询
- Multi Match - 多字段匹配
- Term - 精确匹配
- Phrase - 短语匹配
- Prefix - 前缀匹配
- Wildcard - 通配符匹配
- Regexp - 正则表达式匹配
- Fuzzy - 模糊匹配

**搜索建议**:
- 输入: `go`
- 返回: `golang`, `go gin`, `go grpc`, `go redis`, `go elasticsearch`

**自动补全**:
- 基于Completion Suggester
- 支持拼音补全
- 支持中文补全

**搜索纠错**:
- 输入: `elastcsearch`
- 自动提示: `elasticsearch`

**拼音搜索**:
- 输入: `zhangsan` 或 `zs` 或 `张三`
- 均能搜索到相关内容

**同义词搜索**:
- `golang` = `go`
- `js` = `javascript`
- `db` = `database`

#### 2.1.4 排序系统

**BM25排序**:
- 默认排序算法
- 基于TF-IDF改进

**热度排序**:
```
score = 点击量 × 0.4 + 收藏量 × 0.3 + 评论量 × 0.2 + 时间衰减 × 0.1
```

**时间排序**:
- 最新优先

**个性化排序**:
- 基于用户搜索历史
- 基于用户点击行为
- 基于用户收藏
- 动态排序

### 2.2 爬虫系统

#### 2.2.1 Web Crawler

**爬取模式**:
- 深度爬取 - 递归爬取所有链接
- 广度爬取 - 按层级爬取
- 增量爬取 - 只爬取更新内容
- 断点续爬 - 支持中断后继续

**Sitemap解析**:
- 支持sitemap.xml格式
- 自动解析站点地图

**RSS解析**:
- 支持rss.xml格式
- 自动订阅RSS源

**Robots协议**:
- 遵守robots.txt规则
- 自动解析爬取限制

**页面解析**:
- 提取title
- 提取description
- 提取keywords
- 提取正文
- 提取图片
- 提取链接

### 2.3 文档搜索

**支持格式**:
- PDF → OCR识别
- Word → 文本提取
- Excel → Sheet数据提取
- Markdown → HTML转换
- Txt → 纯文本
- HTML → 内容提取

### 2.4 CMS系统

**内容管理**:
- 创建内容
- 编辑内容
- 删除内容
- 内容审核
- 内容发布

**分类管理**:
- 树形结构分类
- 支持多级分类
- 分类排序

**标签管理**:
- 标签创建
- 标标签删除
- 自动推荐标签

### 2.5 推荐系统

**热门推荐**:
- 基于PV (页面浏览量)
- 基于UV (独立访客)
- 基于点击率

**协同过滤**:
- UserCF (基于用户的协同过滤)
- ItemCF (基于物品的协同过滤)

**内容推荐**:
- 基于Tag (标签)
- 基于Category (分类)
- 基于Keyword (关键词)

### 2.6 Analytics分析平台

**搜索词排行**:
- Top100搜索词
- 搜索趋势分析

**无结果搜索**:
- 统计无结果搜索词
- 优化搜索体验

**用户点击热力图**:
- 记录点击位置
- 记录点击时间
- 记录点击内容

**搜索转化率**:
- 搜索 → 点击 → 阅读 → 收藏
- 漏斗分析

### 2.7 AI检索增强

**RAG模式**:
- Retrieval-Augmented Generation
- 检索增强生成

**Embedding模型**:
- BGE-M3
- Qwen Embedding
- OpenAI Embedding

**向量数据库**:
- Elasticsearch Dense Vector
- Milvus
- Qdrant

**Hybrid Search**:
- BM25 + Vector Search
- 混合搜索

**AI问答流程**:
1. 用户提问
2. 向量检索
3. TopK文档
4. LLM生成
5. 答案生成

### 2.8 权限系统

**RBAC角色**:
- SuperAdmin - 超级管理员
- Admin - 管理员
- Editor - 编辑
- User - 普通用户
- Guest - 访客

**权限粒度**:
- 菜单权限
- 按钮权限
- 接口权限
- 数据范围权限

## 3. 非功能需求

### 3.1 性能需求

| 指标 | 目标值 |
|------|--------|
| 响应时间 | < 200ms (95%请求) |
| QPS | 10000+ |
| TPS | 3000+ |
| 文档数量 | 1000万+ |
| 用户数量 | 50万+ |
| 可用性 | 99.9% |

### 3.2 安全需求

1. **认证授权**: JWT + OAuth2.0
2. **数据加密**: 传输加密(TLS) + 存储加密
3. **审计日志**: 记录所有关键操作
4. **防攻击**: SQL注入、XSS、CSRF防护
5. **数据备份**: 定期备份，支持恢复

### 3.3 可扩展性需求

1. **水平扩展**: 支持服务水平扩展
2. **垂直扩展**: 支持资源垂直扩展
3. **模块化**: 松耦合，高内聚
4. **插件化**: 支持功能插件扩展

### 3.4 可维护性需求

1. **日志规范**: 统一日志格式
2. **监控告警**: 完善的监控体系
3. **文档完整**: 详细的开发文档
4. **代码规范**: 统一的代码风格

## 4. 技术架构设计

### 4.1 整体架构

```
                         用户

                           │

                           ▼

                    API Gateway

                           │

     ┌───────────────┬───────────────┬───────────────┐

     ▼               ▼               ▼

 User Service   Search Service   Content Service

     │               │               │

     ▼               ▼               ▼

 MySQL       Elasticsearch      MinIO

                     │

                     ▼

              Index Service

                     │

                     ▼

                   Kafka

                     │

                     ▼

             Recommendation

                     │

                     ▼

             Analytics Service
```

### 4.2 微服务划分

| 服务名 | 职责 | 端口 |
|--------|------|------|
| gateway-service | API网关，路由、限流、认证 | 8080 |
| user-service | 用户管理、认证授权、RBAC权限 | 8081 |
| search-service | 搜索核心服务，查询解析、搜索执行、排序 | 8082 |
| index-service | 索引管理，文档索引、索引同步 | 8083 |
| crawler-service | 爬虫服务，网页抓取、内容解析 | 8084 |
| content-service | 内容管理服务，CMS功能 | 8085 |
| recommend-service | 推荐服务，协同过滤、内容推荐 | 8086 |
| analytics-service | 分析服务，统计报表、热力图 | 8087 |
| ai-service | AI服务，向量搜索、RAG问答 | 8088 |
| notification-service | 通知服务，消息推送 | 8089 |

### 4.3 DDD架构

```
┌─────────────────────────────────────────────────────┐
│                   接口层 (Interfaces)                │
│  ┌─────────────┐ ┌─────────────┐ ┌─────────────┐    │
│  │   HTTP API  │ │   gRPC API  │ │   DTO       │    │
│  └─────────────┘ └─────────────┘ └─────────────┘    │
├─────────────────────────────────────────────────────┤
│                   应用层 (Application)               │
│  ┌─────────────┐ ┌─────────────┐ ┌─────────────┐    │
│  │   Command   │ │   Query     │ │   Event     │    │
│  │   Handlers  │ │   Handlers  │ │   Handlers  │    │
│  └─────────────┘ └─────────────┘ └─────────────┘    │
├─────────────────────────────────────────────────────┤
│                   领域层 (Domain)                    │
│  ┌─────────────┐ ┌─────────────┐ ┌─────────────┐    │
│  │   Search    │ │   Content   │ │   User      │    │
│  │   Domain    │ │   Domain    │ │   Domain    │    │
│  └─────────────┘ └─────────────┘ └─────────────┘    │
├─────────────────────────────────────────────────────┤
│                   基础设施层 (Infrastructure)         │
│  ┌─────────────┐ ┌─────────────┐ ┌─────────────┐    │
│  │ Persistence │ │   Cache     │ │   Search    │    │
│  │   (MySQL)   │ │   (Redis)   │ │   (ES)      │    │
│  └─────────────┘ └─────────────┘ └─────────────┘    │
│  ┌─────────────┐ ┌─────────────┐ ┌─────────────┐    │
│  │   Message   │ │   Storage   │ │   External  │    │
│  │   (Kafka)   │ │   (MinIO)   │ │   Services  │    │
│  └─────────────┘ └─────────────┘ └─────────────┘    │
└─────────────────────────────────────────────────────┘
```

### 4.4 CQRS模式

**Command (写操作)**:
- 通过Kafka事件异步处理
- 保证数据一致性
- 支持事件溯源

**Query (读操作)**:
- 直接从Elasticsearch读取
- 支持复杂查询
- 高性能读取

**Event Sourcing**:
- 关键业务事件持久化到Kafka
- 支持事件重放
- 支持审计追踪

### 4.5 事件驱动架构

```
┌─────────────┐    ┌─────────────┐    ┌─────────────┐
│   Command   │───▶│    Kafka    │───▶│   Event     │
│   Service   │    │   Broker    │    │   Handlers  │
└─────────────┘    └─────────────┘    └─────────────┘
                          │
                          ▼
                   ┌─────────────┐
                   │   Index     │
                   │   Service   │
                   └─────────────┘
                          │
                          ▼
                   ┌─────────────┐
                   │Elasticsearch│
                   └─────────────┘
```

## 5. 数据流设计

### 5.1 搜索数据流

```
用户搜索请求
    │
    ▼
API Gateway (路由、限流、认证)
    │
    ▼
Search Service (查询解析、搜索执行)
    │
    ▼
Elasticsearch (全文搜索)
    │
    ▼
Search Service (结果排序、聚合)
    │
    ▼
API Gateway (响应封装)
    │
    ▼
用户搜索结果
```

### 5.2 索引数据流

```
内容创建/更新
    │
    ▼
Content Service (数据验证、持久化)
    │
    ▼
Kafka (事件发布)
    │
    ▼
Index Service (事件消费、索引构建)
    │
    ▼
Elasticsearch (索引更新)
    │
    ▼
搜索服务可搜索
```

### 5.3 推荐数据流

```
用户行为数据
    │
    ▼
Analytics Service (行为收集、统计)
    │
    ▼
Kafka (事件发布)
    │
    ▼
Recommend Service (算法计算、推荐生成)
    │
    ▼
Redis (推荐结果缓存)
    │
    ▼
用户推荐展示
```

## 6. 部署架构

### 6.1 Docker部署

```yaml
version: '3.8'
services:
  gateway:
    build: ./cmd/gateway
    ports:
      - "8080:8080"
    depends_on:
      - user-service
      - search-service
      - content-service

  user-service:
    build: ./cmd/user-service
    ports:
      - "8081:8081"
    depends_on:
      - mysql
      - redis

  search-service:
    build: ./cmd/search-service
    ports:
      - "8082:8082"
    depends_on:
      - elasticsearch
      - redis

  # ... 其他服务
```

### 6.2 Kubernetes部署

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: gateway
spec:
  replicas: 3
  selector:
    matchLabels:
      app: gateway
  template:
    metadata:
      labels:
        app: gateway
    spec:
      containers:
      - name: gateway
        image: searchx/gateway:latest
        ports:
        - containerPort: 8080
        resources:
          requests:
            memory: "256Mi"
            cpu: "250m"
          limits:
            memory: "512Mi"
            cpu: "500m"
```

## 7. 监控与运维

### 7.1 监控指标

**系统指标**:
- CPU使用率
- 内存使用率
- 磁盘使用率
- 网络流量

**应用指标**:
- QPS (每秒查询数)
- TPS (每秒事务数)
- 响应时间
- 错误率

**业务指标**:
- 搜索成功率
- 搜索转化率
- 用户活跃度
- 内容更新频率

### 7.2 告警规则

**严重告警**:
- 服务不可用
- 数据库连接失败
- 缓存服务不可用

**警告告警**:
- 响应时间过高
- 错误率过高
- 资源使用率过高

**通知告警**:
- 服务重启
- 配置变更
- 版本更新

## 8. 安全设计

### 8.1 认证授权

**JWT认证**:
- Access Token - 短期令牌
- Refresh Token - 长期令牌
- Token刷新机制

**OAuth2.0**:
- 授权码模式
- 客户端模式
- 密码模式

### 8.2 数据安全

**传输安全**:
- HTTPS加密
- TLS 1.3

**存储安全**:
- 敏感数据加密
- 数据脱敏
- 数据备份

**访问控制**:
- IP白名单
- 频率限制
- 权限验证

## 9. 测试策略

### 9.1 测试类型

**单元测试**:
- 覆盖率 > 80%
- 核心逻辑100%覆盖

**集成测试**:
- 服务间集成测试
- 数据库集成测试
- 缓存集成测试

**E2E测试**:
- 关键业务流程测试
- 用户场景测试

**性能测试**:
- 压力测试
- 负载测试
- 稳定性测试

### 9.2 测试工具

- **单元测试**: Go testing, testify
- **集成测试**: Docker, testcontainers
- **E2E测试**: Cypress, Playwright
- **性能测试**: k6, wrk

## 10. 项目里程碑

### 第一阶段：系统需求分析与架构设计
- 系统架构设计
- 微服务划分
- 数据库设计
- API设计

### 第二阶段：核心基础设施搭建
- 项目结构初始化
- 基础框架搭建
- CI/CD流水线

### 第三阶段：搜索核心实现
- Query Parser
- Elasticsearch集成
- 搜索API

### 第四阶段：内容管理与爬虫
- CMS系统
- 爬虫服务
- 文档解析

### 第五阶段：推荐与分析系统
- 推荐算法
- 数据分析
- 报表系统

### 第六阶段：AI增强功能
- 向量搜索
- RAG问答
- 混合搜索

### 第七阶段：前端界面开发
- 用户搜索界面
- 管理后台

### 第八阶段：部署与优化
- Docker容器化
- Kubernetes部署
- 性能优化