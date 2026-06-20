import { useState } from "react"
import { Table, Card, Button, Space, Tag, Typography, Tooltip, Popconfirm, message } from "antd"
import { PlusOutlined, EditOutlined, DeleteOutlined, CheckCircleOutlined } from "@ant-design/icons"
import type { ColumnsType } from "antd/es/table"

const { Title, Text } = Typography

interface AIModel {
  key: number
  id: number
  name: string
  type: string
  provider: string
  dimensions: number
  status: string
  usageCount: number
}

const mockModels: AIModel[] = [
  { key: 1, id: 1, name: "text-embedding-3-small", type: "embedding", provider: "OpenAI", dimensions: 1536, status: "active", usageCount: 156789 },
  { key: 2, id: 2, name: "text-embedding-ada-002", type: "embedding", provider: "OpenAI", dimensions: 1536, status: "active", usageCount: 89234 },
  { key: 3, id: 3, name: "bge-large-zh", type: "embedding", provider: "BAAI", dimensions: 1024, status: "active", usageCount: 45678 },
  { key: 4, id: 4, name: "gpt-4o", type: "chat", provider: "OpenAI", dimensions: 0, status: "active", usageCount: 23456 },
  { key: 5, id: 5, name: "deepseek-chat", type: "chat", provider: "DeepSeek", dimensions: 0, status: "active", usageCount: 12345 },
]

export function ModelsPage() {
  const [data] = useState<AIModel[]>(mockModels)

  const columns: ColumnsType<AIModel> = [
    {
      title: "模型名称", dataIndex: "name", key: "name",
      render: (text) => <Text strong>{text}</Text>,
    },
    {
      title: "类型", dataIndex: "type", key: "type", width: 120,
      render: (type) => <Tag color={type === "embedding" ? "blue" : "purple"}>{type}</Tag>,
    },
    { title: "提供商", dataIndex: "provider", key: "provider", width: 120 },
    { title: "维度", dataIndex: "dimensions", key: "dimensions", width: 100, render: (d) => d || "-" },
    {
      title: "状态", dataIndex: "status", key: "status", width: 100,
      render: (status) => (
        <Tag icon={<CheckCircleOutlined />} color="success">
          {status === "active" ? "活跃" : "禁用"}
        </Tag>
      ),
    },
    { title: "使用次数", dataIndex: "usageCount", key: "usageCount", width: 120, sorter: (a, b) => a.usageCount - b.usageCount, render: (c) => c.toLocaleString() },
    {
      title: "操作", key: "action", width: 120,
      render: (_, record) => (
        <Space size="small">
          <Tooltip title="编辑"><Button type="text" icon={<EditOutlined />} size="small" /></Tooltip>
          <Popconfirm title="确定要删除吗？" onConfirm={() => message.success("删除成功")} okText="确定" cancelText="取消">
            <Tooltip title="删除"><Button type="text" icon={<DeleteOutlined />} size="small" danger /></Tooltip>
          </Popconfirm>
        </Space>
      ),
    },
  ]

  return (
    <div>
      <div style={{ marginBottom: 24, display: "flex", justifyContent: "space-between" }}>
        <Title level={4} style={{ margin: 0 }}>模型管理</Title>
        <Button type="primary" icon={<PlusOutlined />}>添加模型</Button>
      </div>
      <Card>
        <Table columns={columns} dataSource={data} pagination={{ pageSize: 10 }} />
      </Card>
    </div>
  )
}

export default ModelsPage