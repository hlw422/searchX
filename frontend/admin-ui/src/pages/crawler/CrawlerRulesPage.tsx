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
  Switch,
  Select,
  InputNumber,
} from "antd"
import {
  PlusOutlined,
  EditOutlined,
  DeleteOutlined,
  SettingOutlined,
  FilterOutlined,
  CodeOutlined,
} from "@ant-design/icons"
import type { ColumnsType } from "antd/es/table"

const { Title, Text } = Typography

interface CrawlRule {
  key: number
  id: number
  name: string
  type: string
  pattern: string
  action: string
  priority: number
  status: string
  createdAt: string
}

const mockRules: CrawlRule[] = [
  {
    key: 1,
    id: 1001,
    name: "排除登录页面",
    type: "url",
    pattern: "*/login*",
    action: "exclude",
    priority: 1,
    status: "active",
    createdAt: "2026-01-15 10:00:00",
  },
  {
    key: 2,
    id: 1002,
    name: "排除管理后台",
    type: "url",
    pattern: "*/admin*",
    action: "exclude",
    priority: 1,
    status: "active",
    createdAt: "2026-01-20 14:30:00",
  },
  {
    key: 3,
    id: 1003,
    name: "只抓取文档页面",
    type: "url",
    pattern: "*/doc*",
    action: "include",
    priority: 2,
    status: "active",
    createdAt: "2026-01-25 09:15:00",
  },
  {
    key: 4,
    id: 1004,
    name: "提取文章标题",
    type: "selector",
    pattern: "h1.title",
    action: "extract",
    priority: 3,
    status: "active",
    createdAt: "2026-02-01 11:00:00",
  },
  {
    key: 5,
    id: 1005,
    name: "提取文章内容",
    type: "selector",
    pattern: "article.content",
    action: "extract",
    priority: 3,
    status: "active",
    createdAt: "2026-02-05 16:45:00",
  },
  {
    key: 6,
    id: 1006,
    name: "排除图片资源",
    type: "content_type",
    pattern: "image/*",
    action: "exclude",
    priority: 1,
    status: "active",
    createdAt: "2026-02-10 13:20:00",
  },
]

export function CrawlerRulesPage() {
  const [data, setData] = useState<CrawlRule[]>(mockRules)
  const [isModalOpen, setIsModalOpen] = useState(false)
  const [editingRecord, setEditingRecord] = useState<CrawlRule | null>(null)
  const [form] = Form.useForm()

  const handleAdd = () => {
    setEditingRecord(null)
    form.resetFields()
    setIsModalOpen(true)
  }

  const handleEdit = (record: CrawlRule) => {
    setEditingRecord(record)
    form.setFieldsValue(record)
    setIsModalOpen(true)
  }

  const handleDelete = (key: number) => {
    setData(data.filter((item) => item.key !== key))
    message.success("删除成功")
  }

  const handleToggleStatus = (key: number) => {
    setData(
      data.map((item) =>
        item.key === key
          ? { ...item, status: item.status === "active" ? "inactive" : "active" }
          : item
      )
    )
    message.success("状态更新成功")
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
        const newRule: CrawlRule = {
          key: Date.now(),
          id: Date.now(),
          ...values,
          status: "active",
          createdAt: new Date().toISOString(),
        }
        setData([newRule, ...data])
        message.success("创建成功")
      }
      setIsModalOpen(false)
    })
  }

  const getTypeTag = (type: string) => {
    const typeMap: Record<string, { color: string; text: string }> = {
      url: { color: "blue", text: "URL" },
      selector: { color: "green", text: "选择器" },
      content_type: { color: "purple", text: "内容类型" },
      header: { color: "orange", text: "请求头" },
    }
    const { color, text } = typeMap[type] || { color: "default", text: type }
    return <Tag color={color}>{text}</Tag>
  }

  const getActionTag = (action: string) => {
    const actionMap: Record<string, { color: string; text: string }> = {
      include: { color: "success", text: "包含" },
      exclude: { color: "error", text: "排除" },
      extract: { color: "processing", text: "提取" },
      transform: { color: "warning", text: "转换" },
    }
    const { color, text } = actionMap[action] || { color: "default", text: action }
    return <Tag color={color}>{text}</Tag>
  }

  const columns: ColumnsType<CrawlRule> = [
    {
      title: "规则名称",
      dataIndex: "name",
      key: "name",
      render: (text, record) => (
        <Space>
          <FilterOutlined style={{ color: "#1890ff" }} />
          <Text strong>{text}</Text>
        </Space>
      ),
    },
    {
      title: "类型",
      dataIndex: "type",
      key: "type",
      width: 120,
      render: (type) => getTypeTag(type),
    },
    {
      title: "模式",
      dataIndex: "pattern",
      key: "pattern",
      render: (pattern) => <Text code>{pattern}</Text>,
    },
    {
      title: "动作",
      dataIndex: "action",
      key: "action",
      width: 100,
      render: (action) => getActionTag(action),
    },
    {
      title: "优先级",
      dataIndex: "priority",
      key: "priority",
      width: 100,
      sorter: (a, b) => a.priority - b.priority,
    },
    {
      title: "状态",
      dataIndex: "status",
      key: "status",
      width: 100,
      render: (status, record) => (
        <Switch
          checked={status === "active"}
          onChange={() => handleToggleStatus(record.key)}
          checkedChildren="启用"
          unCheckedChildren="禁用"
        />
      ),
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
          规则配置
        </Title>
        <Button type="primary" icon={<PlusOutlined />} onClick={handleAdd}>
          新建规则
        </Button>
      </div>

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
        title={editingRecord ? "编辑规则" : "新建规则"}
        open={isModalOpen}
        onOk={handleModalOk}
        onCancel={() => setIsModalOpen(false)}
        width={640}
      >
        <Form form={form} layout="vertical">
          <Form.Item
            name="name"
            label="规则名称"
            rules={[{ required: true, message: "请输入规则名称" }]}
          >
            <Input placeholder="请输入规则名称" />
          </Form.Item>
          <Form.Item
            name="type"
            label="类型"
            rules={[{ required: true, message: "请选择类型" }]}
          >
            <Select
              placeholder="请选择类型"
              options={[
                { value: "url", label: "URL" },
                { value: "selector", label: "选择器" },
                { value: "content_type", label: "内容类型" },
                { value: "header", label: "请求头" },
              ]}
            />
          </Form.Item>
          <Form.Item
            name="pattern"
            label="模式"
            rules={[{ required: true, message: "请输入模式" }]}
          >
            <Input placeholder="请输入匹配模式" />
          </Form.Item>
          <Form.Item
            name="action"
            label="动作"
            rules={[{ required: true, message: "请选择动作" }]}
          >
            <Select
              placeholder="请选择动作"
              options={[
                { value: "include", label: "包含" },
                { value: "exclude", label: "排除" },
                { value: "extract", label: "提取" },
                { value: "transform", label: "转换" },
              ]}
            />
          </Form.Item>
          <Form.Item
            name="priority"
            label="优先级"
            rules={[{ required: true, message: "请输入优先级" }]}
          >
            <InputNumber min={1} max={10} placeholder="请输入优先级" />
          </Form.Item>
        </Form>
      </Modal>
    </div>
  )
}

export default CrawlerRulesPage
