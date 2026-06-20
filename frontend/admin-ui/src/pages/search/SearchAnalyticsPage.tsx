import { useState } from "react"
import {
  Card,
  Row,
  Col,
  Statistic,
  Table,
  Tag,
  Typography,
  Space,
  DatePicker,
  Select,
  Button,
} from "antd"
import {
  SearchOutlined,
  ArrowUpOutlined,
  ArrowDownOutlined,
  BarChartOutlined,
  LineChartOutlined,
  PieChartOutlined,
  ExportOutlined,
} from "@ant-design/icons"
import type { ColumnsType } from "antd/es/table"

const { Title, Text } = Typography
const { RangePicker } = DatePicker

interface SearchKeyword {
  key: number
  keyword: string
  count: number
  trend: "up" | "down"
  change: number
  avgResults: number
  clickRate: number
}

interface SearchTrend {
  date: string
  searches: number
  users: number
  clicks: number
}

const mockKeywords: SearchKeyword[] = [
  { key: 1, keyword: "Go 并发编程", count: 1560, trend: "up", change: 12, avgResults: 156, clickRate: 78 },
  { key: 2, keyword: "Elasticsearch 优化", count: 1234, trend: "up", change: 8, avgResults: 89, clickRate: 65 },
  { key: 3, keyword: "React 19 新特性", count: 987, trend: "down", change: 3, avgResults: 234, clickRate: 72 },
  { key: 4, keyword: "Kubernetes 部署", count: 876, trend: "up", change: 15, avgResults: 67, clickRate: 58 },
  { key: 5, keyword: "TypeScript 泛型", count: 654, trend: "down", change: 5, avgResults: 123, clickRate: 82 },
  { key: 6, keyword: "Redis 缓存", count: 543, trend: "up", change: 10, avgResults: 45, clickRate: 71 },
  { key: 7, keyword: "Docker 容器", count: 432, trend: "up", change: 7, avgResults: 78, clickRate: 68 },
  { key: 8, keyword: "微服务架构", count: 321, trend: "down", change: 2, avgResults: 189, clickRate: 75 },
]

const mockTrends: SearchTrend[] = [
  { date: "2026-06-12", searches: 2456, users: 1234, clicks: 5678 },
  { date: "2026-06-13", searches: 2789, users: 1456, clicks: 6234 },
  { date: "2026-06-14", searches: 3123, users: 1678, clicks: 7123 },
  { date: "2026-06-15", searches: 2987, users: 1567, clicks: 6789 },
  { date: "2026-06-16", searches: 3456, users: 1789, clicks: 7890 },
  { date: "2026-06-17", searches: 3234, users: 1678, clicks: 7456 },
  { date: "2026-06-18", searches: 3567, users: 1890, clicks: 8123 },
]

export function SearchAnalyticsPage() {
  const [timeRange, setTimeRange] = useState<string>("7d")

  const columns: ColumnsType<SearchKeyword> = [
    {
      title: "排名",
      key: "rank",
      width: 60,
      render: (_, __, index) => (
        <div
          style={{
            width: 24,
            height: 24,
            borderRadius: "50%",
            background: index < 3 ? "#1890ff" : "rgba(255, 255, 255, 0.08)",
            display: "flex",
            alignItems: "center",
            justifyContent: "center",
            fontSize: 12,
            fontWeight: 600,
          }}
        >
          {index + 1}
        </div>
      ),
    },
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
      width: 100,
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
    {
      title: "平均结果数",
      dataIndex: "avgResults",
      key: "avgResults",
      width: 100,
    },
    {
      title: "点击率",
      dataIndex: "clickRate",
      key: "clickRate",
      width: 100,
      render: (rate) => (
        <Text type={rate > 70 ? "success" : rate > 50 ? "warning" : "danger"}>
          {rate}%
        </Text>
      ),
    },
  ]

  return (
    <div>
      <div style={{ marginBottom: 24, display: "flex", justifyContent: "space-between" }}>
        <Title level={4} style={{ margin: 0 }}>
          搜索分析
        </Title>
        <Space>
          <Select
            value={timeRange}
            onChange={setTimeRange}
            style={{ width: 120 }}
            options={[
              { value: "1d", label: "今天" },
              { value: "7d", label: "最近7天" },
              { value: "30d", label: "最近30天" },
              { value: "90d", label: "最近90天" },
            ]}
          />
          <RangePicker style={{ width: 250 }} />
          <Button icon={<ExportOutlined />}>导出报表</Button>
        </Space>
      </div>

      {/* Statistics Cards */}
      <Row gutter={[16, 16]} style={{ marginBottom: 24 }}>
        <Col xs={24} sm={12} lg={6}>
          <Card>
            <Statistic
              title="总搜索次数"
              value={28456}
              prefix={<SearchOutlined />}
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
              title="搜索用户数"
              value={12845}
              prefix={<BarChartOutlined />}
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
              title="平均点击率"
              value={72.5}
              suffix="%"
              prefix={<LineChartOutlined />}
            />
          </Card>
        </Col>
        <Col xs={24} sm={12} lg={6}>
          <Card>
            <Statistic
              title="无结果搜索"
              value={1234}
              prefix={<PieChartOutlined />}
              suffix={
                <Text type="danger" style={{ fontSize: 14 }}>
                  <ArrowDownOutlined /> 5%
                </Text>
              }
            />
          </Card>
        </Col>
      </Row>

      <Row gutter={[16, 16]}>
        {/* Search Trends Chart */}
        <Col xs={24} lg={16}>
          <Card title="搜索趋势" extra={<a href="#">查看详情</a>}>
            <div
              style={{
                height: 300,
                display: "flex",
                alignItems: "center",
                justifyContent: "center",
                background: "rgba(255, 255, 255, 0.02)",
                borderRadius: 8,
              }}
            >
              <Space direction="vertical" align="center">
                <BarChartOutlined style={{ fontSize: 48, color: "#1890ff" }} />
                <Text type="secondary">搜索趋势图表</Text>
                <Text type="secondary" style={{ fontSize: 12 }}>
                  （需集成 ECharts 或 Recharts）
                </Text>
              </Space>
            </div>
          </Card>
        </Col>

        {/* Search Distribution */}
        <Col xs={24} lg={8}>
          <Card title="搜索类型分布">
            <Space direction="vertical" style={{ width: "100%" }}>
              {[
                { type: "全文搜索", count: 18456, percent: 65 },
                { type: "语义搜索", count: 5678, percent: 20 },
                { type: "混合搜索", count: 2834, percent: 10 },
                { type: "精确搜索", count: 1488, percent: 5 },
              ].map((item) => (
                <div key={item.type}>
                  <div style={{ display: "flex", justifyContent: "space-between", marginBottom: 4 }}>
                    <Text>{item.type}</Text>
                    <Text type="secondary">{item.count.toLocaleString()}</Text>
                  </div>
                  <div
                    style={{
                      height: 8,
                      background: "rgba(255, 255, 255, 0.08)",
                      borderRadius: 4,
                    }}
                  >
                    <div
                      style={{
                        height: "100%",
                        width: `${item.percent}%`,
                        background: "linear-gradient(90deg, #1890ff, #722ed1)",
                        borderRadius: 4,
                      }}
                    />
                  </div>
                </div>
              ))}
            </Space>
          </Card>
        </Col>
      </Row>

      {/* Top Keywords Table */}
      <Card title="热门搜索词" style={{ marginTop: 16 }}>
        <Table
          columns={columns}
          dataSource={mockKeywords}
          pagination={false}
        />
      </Card>
    </div>
  )
}

export default SearchAnalyticsPage