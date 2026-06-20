# SearchX 性能优化指南

本文档提供了 SearchX 平台的性能优化建议和最佳实践。

## 目录

1. [数据库优化](#数据库优化)
2. [缓存策略](#缓存策略)
3. [搜索优化](#搜索优化)
4. [应用层优化](#应用层优化)
5. [基础设施优化](#基础设施优化)
6. [监控和调优](#监控和调优)

## 数据库优化

### MySQL 优化

#### 连接池配置
```yaml
database:
  max_idle_conns: 10
  max_open_conns: 100
  conn_max_lifetime: 3600
  conn_max_idle_time: 300
```

#### 索引优化
1. **主键索引**: 确保所有表都有合适的主键
2. **复合索引**: 为常用查询创建复合索引
3. **覆盖索引**: 尽量使用覆盖索引减少回表查询

```sql
-- 示例：为搜索历史表创建复合索引
CREATE INDEX idx_search_history_user_query ON search_history(user_id, query);
CREATE INDEX idx_search_history_created ON search_history(created_at);
```

#### 查询优化
1. 避免 `SELECT *`，只查询需要的字段
2. 使用 `LIMIT` 限制结果集大小
3. 避免在 WHERE 子句中使用函数
4. 使用 EXPLAIN 分析查询计划

```sql
-- 好的实践
SELECT id, title, summary FROM contents WHERE status = 'published' LIMIT 20;

-- 避免
SELECT * FROM contents WHERE YEAR(created_at) = 2024;
```

#### 分区表
对于大表（如搜索历史、分析事件），考虑使用分区表：

```sql
-- 按日期分区
ALTER TABLE search_history PARTITION BY RANGE (YEAR(created_at)) (
    PARTITION p2023 VALUES LESS THAN (2024),
    PARTITION p2024 VALUES LESS THAN (2025),
    PARTITION p2025 VALUES LESS THAN (2026),
    PARTITION p_future VALUES LESS THAN MAXVALUE
);
```

### 读写分离
配置主从复制，将读操作分流到从库：

```yaml
database:
  master:
    host: mysql-master
    port: 3306
  slaves:
    - host: mysql-slave-1
      port: 3306
    - host: mysql-slave-2
      port: 3306
```

## 缓存策略

### Redis 缓存

#### 多级缓存架构
1. **L1 缓存**: 应用内存缓存（进程内）
2. **L2 缓存**: Redis 分布式缓存
3. **L3 缓存**: CDN 缓存（静态资源）

#### 缓存策略
1. **Cache-Aside**: 先查缓存，缓存未命中再查数据库
2. **Write-Through**: 写操作同时更新缓存和数据库
3. **Write-Back**: 写操作只更新缓存，异步更新数据库

#### 缓存键设计
```
searchx:{service}:{resource}:{id}
searchx:search:query:{hash}
searchx:content:popular:{category}
searchx:user:session:{token}
```

#### 缓存过期策略
```yaml
redis:
  default_ttl: 3600  # 1小时
  session_ttl: 86400  # 24小时
  search_result_ttl: 300  # 5分钟
  popular_content_ttl: 1800  # 30分钟
```

### 本地缓存
使用 Go 的 `sync.Map` 或第三方库（如 `bigcache`）：

```go
import "github.com/allegro/bigcache/v3"

cache, _ := bigcache.New(context.Background(), bigcache.Config{
    Shards:             1024,
    LifeWindow:         10 * time.Minute,
    CleanWindow:        5 * time.Minute,
    MaxEntriesInWindow: 1000 * 10 * 60,
    MaxEntrySize:       500,
    Verbose:            true,
})
```

## 搜索优化

### Elasticsearch 优化

#### 索引设计
1. **分片数量**: 根据数据量设置合适的分片数
2. **副本数量**: 生产环境至少 1 个副本
3. **索引生命周期**: 使用 ILM 管理索引生命周期

```json
{
  "settings": {
    "number_of_shards": 3,
    "number_of_replicas": 1,
    "refresh_interval": "30s",
    "translog.durability": "async",
    "translog.sync_interval": "30s"
  }
}
```

#### 查询优化
1. **使用 filter 替代 query**: filter 可以缓存
2. **避免深度分页**: 使用 search_after 替代 from/size
3. **限制返回字段**: 使用 _source filtering
4. **使用 routing**: 对于多租户场景

```json
{
  "query": {
    "bool": {
      "must": [
        { "match": { "title": "search" } }
      ],
      "filter": [
        { "term": { "status": "published" } },
        { "range": { "created_at": { "gte": "2024-01-01" } } }
      ]
    }
  },
  "_source": ["id", "title", "summary"],
  "size": 20
}
```

#### 批量操作
使用 Bulk API 进行批量索引：

```json
{"index": {"_index": "contents", "_id": "1"}}
{"title": "Article 1", "content": "..."}
{"index": {"_index": "contents", "_id": "2"}}
{"title": "Article 2", "content": "..."}
```

#### 缓存配置
```yaml
elasticsearch:
  query_cache_enabled: true
  query_cache_size: "10%"
  fielddata_cache_size: "30%"
  request_cache_enabled: true
```

### 搜索建议优化
1. **Completion Suggester**: 用于自动补全
2. **Phrase Suggester**: 用于拼写纠正
3. **Term Suggester**: 用于单词建议

```json
{
  "suggest": {
    "search-suggest": {
      "prefix": "golang",
      "completion": {
        "field": "suggest",
        "size": 10,
        "fuzzy": {
          "fuzziness": "AUTO"
        }
      }
    }
  }
}
```

## 应用层优化

### Go 应用优化

#### 并发处理
```go
// 使用 goroutine 池
type Pool struct {
    tasks chan func()
}

func NewPool(size int) *Pool {
    p := &Pool{
        tasks: make(chan func(), 1000),
    }
    for i := 0; i < size; i++ {
        go p.worker()
    }
    return p
}

func (p *Pool) worker() {
    for task := range p.tasks {
        task()
    }
}

func (p *Pool) Submit(task func()) {
    p.tasks <- task
}
```

#### 内存优化
1. **使用 sync.Pool**: 复用对象
2. **避免内存泄漏**: 及时关闭资源
3. **使用指针**: 减少值拷贝

```go
var bufferPool = sync.Pool{
    New: func() interface{} {
        return new(bytes.Buffer)
    },
}

func processRequest(data []byte) {
    buf := bufferPool.Get().(*bytes.Buffer)
    defer bufferPool.Put(buf)
    buf.Reset()
    buf.Write(data)
    // 处理数据
}
```

#### HTTP 客户端优化
```go
client := &http.Client{
    Transport: &http.Transport{
        MaxIdleConns:        100,
        MaxIdleConnsPerHost: 100,
        IdleConnTimeout:     90 * time.Second,
        TLSHandshakeTimeout: 10 * time.Second,
    },
    Timeout: 30 * time.Second,
}
```

### API 网关优化

#### 限流配置
```yaml
gateway:
  rate_limit:
    enabled: true
    requests_per_second: 1000
    burst: 2000
    by_ip: true
    by_user: true
```

#### 压缩
```yaml
gateway:
  compression:
    enabled: true
    min_size: 1024
    types:
      - application/json
      - text/html
      - text/css
      - application/javascript
```

#### 连接池
```yaml
gateway:
  upstream:
    keepalive: 100
    keepalive_timeout: 60s
    connect_timeout: 10s
    read_timeout: 30s
    write_timeout: 30s
```

## 基础设施优化

### Kubernetes 优化

#### 资源请求和限制
```yaml
resources:
  requests:
    cpu: 100m
    memory: 128Mi
  limits:
    cpu: 500m
    memory: 512Mi
```

#### HPA 配置
```yaml
apiVersion: autoscaling/v2
kind: HorizontalPodAutoscaler
spec:
  minReplicas: 2
  maxReplicas: 10
  metrics:
    - type: Resource
      resource:
        name: cpu
        target:
          type: Utilization
          averageUtilization: 70
```

#### 节点亲和性
```yaml
affinity:
  nodeAffinity:
    requiredDuringSchedulingIgnoredDuringExecution:
      nodeSelectorTerms:
        - matchExpressions:
            - key: kubernetes.io/e2e-az-name
              operator: In
              values:
                - us-east-1a
                - us-east-1b
```

### 网络优化

#### Ingress 配置
```yaml
annotations:
  nginx.ingress.kubernetes.io/proxy-body-size: "50m"
  nginx.ingress.kubernetes.io/proxy-read-timeout: "600"
  nginx.ingress.kubernetes.io/proxy-send-timeout: "600"
  nginx.ingress.kubernetes.io/proxy-connect-timeout: "60"
  nginx.ingress.kubernetes.io/enable-cors: "true"
  nginx.ingress.kubernetes.io/limit-rps: "100"
```

#### DNS 缓存
在应用中缓存 DNS 解析结果：

```go
import "net"

func init() {
    // 启用 DNS 缓存
    net.DefaultResolver.PreferGo = true
    net.DefaultResolver.Dial = func(ctx context.Context, network, address string) (net.Conn, error) {
        d := net.Dialer{Timeout: 10 * time.Second}
        return d.DialContext(ctx, "udp", "8.8.8.8:53")
    }
}
```

### 存储优化

#### MinIO 优化
```yaml
minio:
  drives_per_set: 4
  sets: 1
  cache:
    enabled: true
    exclude: "*.pdf"
    expiry: 90
    max_use: 80
    watermark: 90
```

#### 本地存储
使用 SSD 存储提高 I/O 性能：

```yaml
storageClass:
  name: fast-ssd
  provisioner: kubernetes.io/aws-ebs
  parameters:
    type: gp3
    iopsPerGB: "10"
    fsType: ext4
```

## 监控和调优

### 关键指标

#### 应用指标
1. **请求延迟**: P50, P95, P99
2. **错误率**: 4xx, 5xx 错误比例
3. **吞吐量**: 每秒请求数 (RPS)
4. **并发数**: 活跃连接数

#### 系统指标
1. **CPU 使用率**: 应用和系统
2. **内存使用率**: 应用和系统
3. **磁盘 I/O**: 读写延迟和吞吐
4. **网络 I/O**: 带宽和延迟

#### 数据库指标
1. **查询延迟**: 平均和最大查询时间
2. **连接数**: 活跃和空闲连接
3. **缓存命中率**: Redis 和 MySQL 缓存
4. **慢查询**: 超过阈值的查询

### 监控工具

#### Prometheus 配置
```yaml
global:
  scrape_interval: 15s
  evaluation_interval: 15s

scrape_configs:
  - job_name: 'searchx'
    static_configs:
      - targets: ['gateway:9090', 'user-service:9090', 'search-service:9090']
    metrics_path: '/metrics'
```

#### Grafana 仪表盘
1. **总览仪表盘**: 整体健康状态
2. **服务仪表盘**: 各服务详细指标
3. **数据库仪表盘**: 数据库性能指标
4. **基础设施仪表盘**: 系统资源使用

#### 告警规则
```yaml
groups:
  - name: searchx-alerts
    rules:
      - alert: HighErrorRate
        expr: sum(rate(http_requests_total{status=~"5.."}[5m])) / sum(rate(http_requests_total[5m])) > 0.05
        for: 5m
        labels:
          severity: critical
        annotations:
          summary: "High error rate detected"
          
      - alert: HighLatency
        expr: histogram_quantile(0.95, sum(rate(http_request_duration_seconds_bucket[5m])) by (le)) > 1
        for: 5m
        labels:
          severity: warning
        annotations:
          summary: "High latency detected"
```

### 性能调优流程

1. **基准测试**: 建立性能基线
2. **瓶颈识别**: 使用监控工具识别瓶颈
3. **优化实施**: 针对性优化
4. **效果验证**: 验证优化效果
5. **持续监控**: 持续监控性能变化

### 性能测试工具

1. **k6**: 负载测试工具
2. **Locust**: Python 负载测试工具
3. **Apache Bench**: HTTP 基准测试
4. **wrk**: HTTP 基准测试工具

```bash
# 使用 k6 运行负载测试
k6 run --vus 100 --duration 5m scripts/load-test.js

# 使用 wrk 进行基准测试
wrk -t12 -c400 -d30s http://localhost:8080/api/v1/search?q=test
```

## 最佳实践总结

### 开发阶段
1. 使用性能分析工具（pprof）
2. 编写基准测试
3. 避免过早优化
4. 关注算法复杂度

### 测试阶段
1. 进行负载测试
2. 进行压力测试
3. 进行浸泡测试
4. 分析性能瓶颈

### 部署阶段
1. 合理配置资源
2. 启用缓存
3. 配置监控
4. 设置告警

### 运维阶段
1. 定期性能评估
2. 容量规划
3. 故障演练
4. 持续优化