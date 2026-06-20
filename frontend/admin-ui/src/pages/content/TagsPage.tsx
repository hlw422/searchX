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
  ColorPicker,
} from "antd"
import {
  PlusOutlined,
  EditOutlined,
  DeleteOutlined,
  TagsOutlined,
} from "@ant-design/icons"
import type { ColumnsType } from "antd/es/table"

const { Title, Text } = Typography

interface TagItem {
  key: number
  id: number
  name: string
  slug: string
  color: string
  description: string
  contentCount: number
  createdAt: string
}

const mockTags: TagItem[] = [
  {
    key: 1,
    id: 1,
    name: "Go",
    slug: "go",
    color: "#00ADD8",
    description: "Go 语言相关",
    contentCount: 89,
    createdAt: "2026-01-15 10:00:00",
  },
  {
    key: 2,
    id: 2,
    name: "React",
    slug: "react",
    color: "#61DAFB",
    description: "React 框架相关",
    contentCount: 123,
    createdAt: "2026-01-20 14:30:00",
  },
  {
    key: 3,
    id: 3,
    name: "Elasticsearch",
    slug: "elasticsearch",
    color: "#FED10A",
    description: "Elasticsearch 搜索引擎",
    contentCount: 67,
    createdAt: "2026-01-25 09:15:00",
  },
  {
    key: 4,
    id: 4,
    name: "Kubernetes",
    slug: "kubernetes",
    color: "#326CE5",
    description: "Kubernetes 容器编排",
    contentCount: 45,
    createdAt: "2026-02-01 11:00:00",
  },
  {
    key: 5,
    id: 5,
    name: "TypeScript",
    slug: "typescript",
    color: "#3178C6",
    description: "TypeScript 语言",
    contentCount: 78,
    createdAt: "2026-02-05 16:45:00",
  },
  {
    key: 6,
    id: 6,
    name: "并发编程",
    slug: "concurrency",
    color: "#FF6B6B",
    description: "并发编程技术",
    contentCount: 34,
    createdAt: "2026-02-10 13:20:00",
  },
  {
    key: 7,
    id: 7,
    name: "微服务",
    slug: "microservices",
    color: "#4ECDC4",
    description: "微服务架构",
    contentCount: 56,
    createdAt: "2026-02-15 15:30:00",
  },
  {
    key: 8,
    id: 8,
    name: "前端",
    slug: "frontend",
    color: "#FF9F0A",
    description: "前端开发技术",
    contentCount: 145,
    createdAt: "2026-02-20 10:45:00",
  },
]

export function TagsPage() {
  const [data, setData] = useState<TagItem[]>(mockTags)
  const [isModalOpen, setIsModalOpen] = useState(false)
  const [editingRecord, setEditingRecord] = useState<TagItem | null>(null)
  const [form] = Form.useForm()
  const [color, setColor] = useState("#1890ff")

  const handleAdd = () => {
    setEditingRecord(null)
    form.resetFields()
    setColor("#1890ff")
    setIsModalOpen(true)
  }

  const handleEdit = (record: TagItem) => {
    setEditingRecord(record)
    form.setFieldsValue(record)
    setColor(record.color)
    setIsModalOpen(true)
  }

  const handleDelete = (key: number) => {
    setData(data.filter((item) => item.key !== key))
    message.success("删除成功")
  }

  const handleModalOk = () => {
    form.validateFields().then((values) => {
      const tagData = { ...values, color }
      if (editingRecord) {
        setData(
          data.map((item) =>
            item.key === editingRecord.key ? { ...item, ...tagData } : item
          )
        )
        message.success("更新成功")
      } else {
        const newTag: TagItem = {
          key: Date.now(),
          id: Date.now(),
          ...tagData,
          contentCount: 0,
          createdAt: new Date().toISOString(),
        }
        setData([newTag, ...data])
        message.success("创建成功")
      }
      setIsModalOpen(false)
    })
  }

  const columns: ColumnsType<TagItem> = [
    {
      title: "标签名称",
      dataIndex: "name",
      key: "name",
      render: (text, record) => (
        <Tag color={record.color} style={{ marginRight: 0 }}>
          {text}
        </Tag>
      ),
    },
    {
      title: "Slug",
      dataIndex: "slug",
      key: "slug",
      render: (text) => <Text code>{text}</Text>,
    },
    {
      title: "颜色",
      dataIndex: "color",
      key: "color",
      width: 100,
      render: (color) => (
        <Space>
          <div
            style={{
              width: 20,
              height: 20,
              borderRadius: 4,
              background: color,
              border: "1px solid rgba(255, 255, 255, 0.1)",
            }}
          />
          <Text code>{color}</Text>
        </Space>
      ),
    },
    {
      title: "描述",
      dataIndex: "description",
      key: "description",
      ellipsis: true,
    },
    {
      title: "内容数量",
      dataIndex: "contentCount",
      key: "contentCount",
      width: 100,
      sorter: (a, b) => a.contentCount - b.contentCount,
    },
    {
      title: "创建时间",
      dataIndex: "createdAt",
      key: "createdAt",
      width: 160,
    },
    {
      title: "操作",
      key: "action",
      width: 120,
      render: (_, record) => (
        <Space size="small">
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
          标签管理
        </Title>
        <Button type="primary" icon={<PlusOutlined />} onClick={handleAdd}>
          新建标签
        </Button>
      </div>

      <Card>
        <div style={{ marginBottom: 16 }}>
          <Space wrap>
            {data.map((tag) => (
              <Tag
                key={tag.id}
                color={tag.color}
                style={{ cursor: "pointer" }}
                onClick={() => handleEdit(tag)}
              >
                {tag.name} ({tag.contentCount})
              </Tag>
            ))}
          </Space>
        </div>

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
        title={editingRecord ? "编辑标签" : "新建标签"}
        open={isModalOpen}
        onOk={handleModalOk}
        onCancel={() => setIsModalOpen(false)}
      >
        <Form form={form} layout="vertical">
          <Form.Item
            name="name"
            label="标签名称"
            rules={[{ required: true, message: "请输入标签名称" }]}
          >
            <Input placeholder="请输入标签名称" />
          </Form.Item>
          <Form.Item
            name="slug"
            label="Slug"
            rules={[{ required: true, message: "请输入 Slug" }]}
          >
            <Input placeholder="请输入 Slug" />
          </Form.Item>
          <Form.Item label="颜色">
            <ColorPicker
              value={color}
              onChange={(value) => setColor(value.toHexString())}
            />
          </Form.Item>
          <Form.Item name="description" label="描述">
            <Input.TextArea placeholder="请输入描述" rows={3} />
          </Form.Item>
        </Form>
      </Modal>
    </div>
  )
}

export default TagsPage