import { Card, Typography, Row, Col, Statistic, Space, Table, Tag, Input, Button } from "antd"
import { SearchOutlined, ExperimentOutlined } from "@ant-design/icons"
import type { ColumnsType } from "antd/es/table"

const { Title, Text } = Typography

interface VectorDoc {
  key: number
  id: number
  title: string
  dimensions: number
  model: string
  indexedAt: string
}

const mockData: VectorDoc[] = [
  { key: 1, id: 1001, title: "深入理解 Go 语言的并发编程模式", dimensions: 1536, model: "text-embedding-3-small", indexedAt: "2026-06-18 22:30:00" },
  { key: 2, id: 1002, title: "Elasticsearch 8.x 新特性与最佳实践", dimensions: 1536, model: "text-embedding-3-small", indexedAt: "2026-06-18 20:15:00" },
  { key: 3, id: 1003, title: "React 19 Server Components 深度解析", dimensions: 768, model: "text-embedding-ada-002", indexedAt: "2026-06-18 18:45:00" },
]

const columns: ColumnsType<VectorDoc> = [
  { title: "标题", dataIndex: "title", key: "title", render: (t) => <Text strong>{t}</Text> },
  { title: "维度", dataIndex: "dimensions", key: "dimensions", width: 100 },
  { title: "模型", dataIndex: "model", key: "model", width: 200, render: (m) => <Tag color="blue">{m}</Tag> },
  { title: "索引时间", dataIndex: "indexedAt", key: "indexedAt", width: 180 },
]

export function VectorSearchPage() {
  return (
    <div>
      <Title level={4}>向量搜索</Title>
      <Row gutter={[16, 16]} style={{ marginBottom: 24 }}>
        <Col xs={24} sm={8}><Card><Statistic title="向量文档数" value={12580} /></Card></Col>
        <Col xs={24} sm={8}><Card><Statistic title="向量维度" value={1536} /></Card></Col>
        <Col xs={24} sm={8}><Card><Statistic title="索引模型" value="text-embedding-3-small" /></Card></Col>
      </Row>
      <Card title="向量搜索测试" style={{ marginBottom: 16 }}>
        <Space.Compact style={{ width: "100%" }}>
          <Input placeholder="输入搜索语句测试向量搜索" prefix={<SearchOutlined />} />
          <Button type="primary" icon={<ExperimentOutlined />}>搜索</Button>
        </Space.Compact>
      </Card>
      <Card title="已索引文档">
        <Table columns={columns} dataSource={mockData} pagination={{ pageSize: 10 }} />
      </Card>
    </div>
  )
}

export default VectorSearchPage