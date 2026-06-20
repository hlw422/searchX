import { useState } from "react"
import {
  Table,
  Card,
  Button,
  Space,
  Tag,
  Input,
  Modal,
  Form,
  message,
  Popconfirm,
  Typography,
  Tooltip,
  Progress,
  Row,
  Col,
  Statistic,
} from "antd"
import {
  PlusOutlined,
  EditOutlined,
  DeleteOutlined,
  SyncOutlined,
  DatabaseOutlined,
  CheckCircleOutlined,
  ExclamationCircleOutlined,
  ClockCircleOutlined,
  ReloadOutlined,
} from "@ant-design/icons"
import type { ColumnsType } from "antd/es/table"

const { Title, Text } = Typography

interface Index {
  key: number
  id: number
  name: string
  alias: string
  status: string
  health: string
  shards: number
  replicas: number
  docsCount: number
  size: string
  createdAt: string
  lastSync: string
}

const mockIndexes: Index[] = [
  {
    key: 1,
    id: 1001,
    name: "articles_v1",
    alias: "articles",
    status: "active",
    health: "green",
    shards: 3,
    replicas: 1,
    docsCount: 12580,
    size: "2.5GB",
    createdAt: "2026-01-15 10:00:00",
    lastSync: "2026-06-18 22:30:00",
  },
  {
    key: 2,
    id: 1002,
    name: "documents_v1",
    alias: "documents",
    status: "active",
    health: "green",
    shards: 2,
    replicas: 1,
    docsCount: 8920,
    size: "1.8GB",
    createdAt: "2026-01-20 14:30:00",
    lastSync: "2026-06-18 22:25:00",
  },
  {
    key: 3,
    id: 1003,
    name: "users_v1",
    alias: "users",
    status: "active",
    health: "green",
    shards: 1,
    replicas: 1,
    docsCount: 52849,
    size: "500MB",
    createdAt: "2026-01-25 09:15:00",
    lastSync: "2026-06-18 22:20:00",
  },
  {
    key: 4,
    id: 1004,
    name: "suggestions_v1",
    alias: "suggestions",
    status: "active",
    health: "yellow",
    shards: 1,
    replicas: 0,
    docsCount: 15670,
    size: "300MB",
    createdAt: "2026-02-01 11:00:00",
    lastSync: "2026-06-18 22:15:00",
  },
  {
    key: 5,
    id: 1005,
    name: "logs_v1",
    alias: "logs",
    status: "inactive",
    health: "red",
    shards: 5,
    replicas: 2,
    docsCount: 1234567,
    size: "15GB",
    createdAt: "2026-02-05 16:45:00",
    lastSync: "2026-06-17 18:30:00",
  },
]

export function IndexesPage() {
  const [data, setData] = useState<Index[]>(mockIndexes)
  const [isModalOpen, setIsModalOpen] = useState(false)
  const [editingRecord, setEditingRecord] = useState<Index | null>(null)
  const [form] = Form.useForm()

  const handleAdd = () => {
    setEditingRecord(null)
    form.resetFields()
    setIsModalOpen(true)
  }

  const handleEdit = (record: Index) => {
    setEditingRecord(record)
    form.setFieldsValue(record)
    setIsModalOpen(true)
  }

  const handleDelete = (key: number) => {
    setData(data.filter((item) => item.key !== key))
    message.success("删除成功")
  }

  const handleSync = (key: number) => {
    message.success("开始同步索引")
  }

  const handleReindex = (key: number) => {
    message.success("开始重建索引")
  }

  const handleModalOk = () => {
    form.validateFields().then((values) => {
      if (editingRecord) {
        setData(
          data.map((item) =>
            item.key === editingRecord.key ? { ...item, ...values } : item
          )
        )
        message.success("更新成功")
      } else {
        const newIndex: Index = {
          key: Date.now(),
          id: Date.now(),
          ...values,
          status: "active",
          health: "green",
          docsCount: 0,
          size: "0MB",
          createdAt: new Date().toISOString(),
          lastSync: new Date().toISOString(),
        }
        setData([newIndex, ...data])
        message.success("创建成功")
      }
      setIsModalOpen(false)
    })
  }

  const getHealthIcon = (health: string) => {
    switch (health) {
      case "green":
        return <CheckCircleOutlined style={{ color: "#52c41a" }} />
      case "yellow":
        return <ExclamationCircleOutlined style={{ color: "#faad14" }} />
      case "red":
        return <ExclamationCircleOutlined style={{ color: "#ff4d4f" }} />
      default:
        return <ClockCircleOutlined style={{ color: "#8c8c8c" }} />
    }
  }

  const getHealthColor = (health: string) => {
    switch (health) {
      case "green":
        return "success"
      case "yellow":
        return "warning"
      case "red":
        return "error"
      default:
        return "default"
    }
  }

  const columns: ColumnsType<Index> = [
    {
      title: "索引名称",
      dataIndex: "name",
      key: "name",
      render: (text, record) => (
        <Space>
          <DatabaseOutlined style={{ color: "#1890ff" }} />
          <div>
            <div>
              <Text strong>{text}</Text>
            </div>
            <div>
              <Text type="secondary" style={{ fontSize: 12 }}>
                别名: {record.alias}
              </Text>
            </div>
          </div>
        </Space>
      ),
    },
    {
      title: "状态",
      dataIndex: "status",
      key: "status",
      width: 100,
      render: (status) => (
        <Tag color={status === "active" ? "success" : "default"}>
          {status === "active" ? "活跃" : "禁用"}
        </Tag>
      ),
    },
    {
      title: "健康状态",
      dataIndex: "health",
      key: "health",
      width: 120,
      render: (health) => (
        <Space>
          {getHealthIcon(health)}
          <Tag color={getHealthColor(health)}>
            {health === "green" ? "健康" : health === "yellow" ? "警告" : "异常"}
          </Tag>
        </Space>
      ),
    },
    {
      title: "分片",
      dataIndex: "shards",
      key: "shards",
      width: 80,
    },
    {
      title: "副本",
      dataIndex: "replicas",
      key: "replicas",
      width: 80,
    },
    {
      title: "文档数",
      dataIndex: "docsCount",
      key: "docsCount",
      width: 100,
      sorter: (a, b) => a.docsCount - b.docsCount,
      render: (count) => count.toLocaleString(),
    },
    {
      title: "大小",
      dataIndex: "size",
      key: "size",
      width: 100,
    },
    {
      title: "最后同步",
      dataIndex: "lastSync",
      key: "lastSync",
      width: 160,
    },
    {
      title: "操作",
      key: "action",
      width: 180,
      render: (_, record) => (
        <Space size="small">
          <Tooltip title="同步">
            <Button
              type="text"
              icon={<SyncOutlined />}
              size="small"
              onClick={() => handleSync(record.key)}
            />
          </Tooltip>
          <Tooltip title="重建索引">
            <Button
              type="text"
              icon={<ReloadOutlined />}
              size="small"
              onClick={() => handleReindex(record.key)}
            />
          </Tooltip>
          <Tooltip title="编辑">
            <Button
              type="text"
              icon={<EditOutlined />}
              size="small"
              onClick={() => handleEdit(record)}
            />
          </Tooltip>
          <Popconfirm
            title="确定要删除吗？"
            onConfirm={() => handleDelete(record.key)}
            okText="确定"
            cancelText="取消"
          >
            <Tooltip title="删除">
              <Button type="text" icon={<DeleteOutlined />} size="small" danger />
            </Tooltip>
          </Popconfirm>
        </Space>
      ),
    },
  ]

  return (
    <div>
      <div style={{ marginBottom: 24, display: "flex", justifyContent: "space-between" }}>
        <Title level={4} style={{ margin: 0 }}>
          索引管理
        </Title>
        <Space>
          <Button icon={<SyncOutlined />}>同步所有</Button>
          <Button type="primary" icon={<PlusOutlined />} onClick={handleAdd}>
            新建索引
          </Button>
        </Space>
      </div>

      {/* Statistics Cards */}
      <Row gutter={[16, 16]} style={{ marginBottom: 24 }}>
        <Col xs={24} sm={12} lg={6}>
          <Card>
            <Statistic
              title="总索引数"
              value={data.length}
              prefix={<DatabaseOutlined />}
            />
          </Card>
        </Col>
        <Col xs={24} sm={12} lg={6}>
          <Card>
            <Statistic
              title="总文档数"
              value={data.reduce((sum, item) => sum + item.docsCount, 0)}
              prefix={<CheckCircleOutlined />}
            />
          </Card>
        </Col>
        <Col xs={24} sm={12} lg={6}>
          <Card>
            <Statistic
              title="健康索引"
              value={data.filter((item) => item.health === "green").length}
              suffix={`/ ${data.length}`}
              prefix={<CheckCircleOutlined />}
            />
          </Card>
        </Col>
        <Col xs={24} sm={12} lg={6}>
          <Card>
            <Statistic
              title="异常索引"
              value={data.filter((item) => item.health === "red").length}
              prefix={<ExclamationCircleOutlined />}
            />
          </Card>
        </Col>
      </Row>

      <Card>
        <Table
          columns={columns}
          dataSource={data}
          pagination={{
            total: data.length,
            pageSize: 10,
            showSizeChanger: true,
            showTotal: (total) => `共 ${total} 条`,
          }}
        />
      </Card>

      <Modal
        title={editingRecord ? "编辑索引" : "新建索引"}
        open={isModalOpen}
        onOk={handleModalOk}
        onCancel={() => setIsModalOpen(false)}
        width={640}
      >
        <Form form={form} layout="vertical">
          <Form.Item
            name="name"
            label="索引名称"
            rules={[{ required: true, message: "请输入索引名称" }]}
          >
            <Input placeholder="请输入索引名称" />
          </Form.Item>
          <Form.Item
            name="alias"
            label="别名"
            rules={[{ required: true, message: "请输入别名" }]}
          >
            <Input placeholder="请输入别名" />
          </Form.Item>
          <Row gutter={16}>
            <Col span={12}>
              <Form.Item
                name="shards"
                label="分片数"
                rules={[{ required: true, message: "请输入分片数" }]}
              >
                <Input type="number" placeholder="请输入分片数" />
              </Form.Item>
            </Col>
            <Col span={12}>
              <Form.Item
                name="replicas"
                label="副本数"
                rules={[{ required: true, message: "请输入副本数" }]}
              >
                <Input type="number" placeholder="请输入副本数" />
              </Form.Item>
            </Col>
          </Row>
        </Form>
      </Modal>
    </div>
  )
}

export default IndexesPage