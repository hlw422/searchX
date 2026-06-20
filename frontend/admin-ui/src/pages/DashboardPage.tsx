import { Row, Col, Card, Statistic, Table, Tag, Progress, Typography, Space } from "antd"
import {
  ArrowUpOutlined,
  ArrowDownOutlined,
  UserOutlined,
  FileTextOutlined,
  SearchOutlined,
  EyeOutlined,
} from "@ant-design/icons"
import type { ColumnsType } from "antd/es/table"

const { Title, Text } = Typography

interface RecentSearch {
  key: number
  keyword: string
  count: number
  trend: "up" | "down"
  change: number
}

interface TopContent {
  key: number
  title: string
  type: string
  views: number
  likes: number
}

const recentSearches: RecentSearch[] = [
  { key: 1, keyword: "Go 并发编程", count: 1560, trend: "up", change: 12 },
  { key: 2, keyword: "Elasticsearch 优化", count: 1234, trend: "up", change: 8 },
  { key: 3, keyword: "React 19 新特性", count: 987, trend: "down", change: 3 },
  { key: 4, keyword: "Kubernetes 部署", count: 876, trend: "up", change: 15 },
  { key: 5, keyword: "TypeScript 泛型", count: 654, trend: "down", change: 5 },
]

const topContents: TopContent[] = [
  { key: 1, title: "深入理解 Go 语言的并发编程模式", type: "article", views: 12580, likes: 342 },
  { key: 2, title: "Elasticsearch 8.x 新特性与最佳实践", type: "document", views: 8920, likes: 256 },
  { key: 3, title: "React 19 Server Components 深度解析", type: "wiki", views: 15670, likes: 489 },
  { key: 4, title: "Kubernetes 微服务部署实战指南", type: "article", views: 9840, likes: 312 },
  { key: 5, title: "TypeScript 5.0 泛型高级用法", type: "code", views: 7650, likes: 198 },
]

const searchColumns: ColumnsType<RecentSearch> = [
  {
    title: "关键词",
    dataIndex: "keyword",
    key: "keyword",
    render: (text) => <Text strong>{text}</Text>,
  },
  {
    title: "搜索次数",
    dataIndex: "count",
    key: "count",
    sorter: (a, b) => a.count - b.count,
    render: (count) => count.toLocaleString(),
  },
  {
    title: "趋势",
    dataIndex: "trend",
    key: "trend",
    render: (trend, record) => (
      <Space>
        {trend === "up" ? (
          <ArrowUpOutlined style={{ color: "#52c41a" }} />
        ) : (
          <ArrowDownOutlined style={{ color: "#ff4d4f" }} />
        )}
        <Text type={trend === "up" ? "success" : "danger"}>
          {record.change}%
        </Text>
      </Space>
    ),
  },
]

const contentColumns: ColumnsType<TopContent> = [
  {
    title: "标题",
    dataIndex: "title",
    key: "title",
    ellipsis: true,
    render: (text) => <Text strong>{text}</Text>,
  },
  {
    title: "类型",
    dataIndex: "type",
    key: "type",
    render: (type) => {
      const colorMap: Record<string, string> = {
        article: "blue",
        document: "green",
        wiki: "purple",
        code: "orange",
      }
      return <Tag color={colorMap[type] || "default"}>{type}</Tag>
    },
  },
  {
    title: "浏览量",
    dataIndex: "views",
    key: "views",
    sorter: (a, b) => a.views - b.views,
    render: (views) => views.toLocaleString(),
  },
  {
    title: "点赞数",
    dataIndex: "likes",
    key: "likes",
    sorter: (a, b) => a.likes - b.likes,
    render: (likes) => likes.toLocaleString(),
  },
]

export function DashboardPage() {
  return (
    <div>
      <Title level={4} style={{ marginBottom: 24 }}>
        仪表板
      </Title>

      {/* Statistics Cards */}
      <Row gutter={[16, 16]}>
        <Col xs={24} sm={12} lg={6}>
          <Card>
            <Statistic
              title="总用户数"
              value={52849}
              prefix={<UserOutlined />}
              suffix={
                <Text type="success" style={{ fontSize: 14 }}>
                  <ArrowUpOutlined /> 12%
                </Text>
              }
            />
          </Card>
        </Col>
        <Col xs={24} sm={12} lg={6}>
          <Card>
            <Statistic
              title="总内容数"
              value={128456}
              prefix={<FileTextOutlined />}
              suffix={
                <Text type="success" style={{ fontSize: 14 }}>
                  <ArrowUpOutlined /> 8%
                </Text>
              }
            />
          </Card>
        </Col>
        <Col xs={24} sm={12} lg={6}>
          <Card>
            <Statistic
              title="今日搜索"
              value={28456}
              prefix={<SearchOutlined />}
              suffix={
                <Text type="danger" style={{ fontSize: 14 }}>
                  <ArrowDownOutlined /> 3%
                </Text>
              }
            />
          </Card>
        </Col>
        <Col xs={24} sm={12} lg={6}>
          <Card>
            <Statistic
              title="今日浏览"
              value={156789}
              prefix={<EyeOutlined />}
              suffix={
                <Text type="success" style={{ fontSize: 14 }}>
                  <ArrowUpOutlined /> 15%
                </Text>
              }
            />
          </Card>
        </Col>
      </Row>

      {/* Charts and Tables */}
      <Row gutter={[16, 16]} style={{ marginTop: 24 }}>
        <Col xs={24} lg={12}>
          <Card title="热门搜索词" extra={<a href="#">查看全部</a>}>
            <Table
              columns={searchColumns}
              dataSource={recentSearches}
              pagination={false}
              size="small"
            />
          </Card>
        </Col>
        <Col xs={24} lg={12}>
          <Card title="热门内容" extra={<a href="#">查看全部</a>}>
            <Table
              columns={contentColumns}
              dataSource={topContents}
              pagination={false}
              size="small"
            />
          </Card>
        </Col>
      </Row>

      {/* System Status */}
      <Row gutter={[16, 16]} style={{ marginTop: 24 }}>
        <Col xs={24} lg={8}>
          <Card title="系统状态">
            <Space direction="vertical" style={{ width: "100%" }}>
              <div>
                <Text>CPU 使用率</Text>
                <Progress percent={45} status="active" />
              </div>
              <div>
                <Text>内存使用率</Text>
                <Progress percent={68} status="active" />
              </div>
              <div>
                <Text>磁盘使用率</Text>
                <Progress percent={32} />
              </div>
            </Space>
          </Card>
        </Col>
        <Col xs={24} lg={8}>
          <Card title="服务状态">
            <Space direction="vertical" style={{ width: "100%" }}>
              {[
                { name: "Elasticsearch", status: "running", health: 98 },
                { name: "Redis", status: "running", health: 99 },
                { name: "MySQL", status: "running", health: 97 },
                { name: "Kafka", status: "running", health: 95 },
                { name: "MinIO", status: "running", health: 100 },
              ].map((service) => (
                <div
                  key={service.name}
                  style={{
                    display: "flex",
                    justifyContent: "space-between",
                    alignItems: "center",
                  }}
                >
                  <Space>
                    <div
                      style={{
                        width: 8,
                        height: 8,
                        borderRadius: "50%",
                        background:
                          service.status === "running" ? "#52c41a" : "#ff4d4f",
                      }}
                    />
                    <Text>{service.name}</Text>
                  </Space>
                  <Text type="success">{service.health}%</Text>
                </div>
              ))}
            </Space>
          </Card>
        </Col>
        <Col xs={24} lg={8}>
          <Card title="快速操作">
            <Space direction="vertical" style={{ width: "100%" }}>
              {[
                { label: "重建索引", description: "重新构建所有搜索索引" },
                { label: "清理缓存", description: "清除所有缓存数据" },
                { label: "数据备份", description: "创建完整的数据备份" },
                { label: "系统检查", description: "运行系统健康检查" },
              ].map((action) => (
                <div
                  key={action.label}
                  style={{
                    padding: "12px 16px",
                    background: "rgba(255, 255, 255, 0.04)",
                    borderRadius: 8,
                    cursor: "pointer",
                    transition: "all 0.2s",
                  }}
                  className="hover:shadow-md"
                >
                  <Text strong>{action.label}</Text>
                  <br />
                  <Text type="secondary" style={{ fontSize: 12 }}>
                    {action.description}
                  </Text>
                </div>
              ))}
            </Space>
          </Card>
        </Col>
      </Row>
    </div>
  )
}

export default DashboardPage