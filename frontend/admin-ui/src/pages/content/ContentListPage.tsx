import { useState } from "react"
import {
  Table,
  Card,
  Button,
  Space,
  Tag,
  Input,
  Select,
  DatePicker,
  Modal,
  Form,
  message,
  Popconfirm,
  Typography,
  Row,
  Col,
  Tooltip,
} from "antd"
import {
  PlusOutlined,
  SearchOutlined,
  EditOutlined,
  DeleteOutlined,
  EyeOutlined,
  FilterOutlined,
  ExportOutlined,
  ImportOutlined,
} from "@ant-design/icons"
import type { ColumnsType } from "antd/es/table"

const { Title, Text } = Typography
const { RangePicker } = DatePicker

interface Content {
  key: number
  id: number
  title: string
  type: string
  status: string
  author: string
  category: string
  tags: string[]
  views: number
  likes: number
  createdAt: string
  updatedAt: string
}

const mockData: Content[] = [
  {
    key: 1,
    id: 1001,
    title: "深入理解 Go 语言的并发编程模式",
    type: "article",
    status: "published",
    author: "Go 语言专家",
    category: "编程语言",
    tags: ["Go", "并发编程"],
    views: 12580,
    likes: 342,
    createdAt: "2026-06-15 10:00:00",
    updatedAt: "2026-06-18 20:30:00",
  },
  {
    key: 2,
    id: 1002,
    title: "Elasticsearch 8.x 新特性与最佳实践",
    type: "document",
    status: "published",
    author: "搜索引擎专家",
    category: "搜索引擎",
    tags: ["Elasticsearch", "搜索"],
    views: 8920,
    likes: 256,
    createdAt: "2026-06-14 15:30:00",
    updatedAt: "2026-06-18 18:15:00",
  },
  {
    key: 3,
    id: 1003,
    title: "React 19 Server Components 深度解析",
    type: "wiki",
    status: "draft",
    author: "前端架构师",
    category: "前端开发",
    tags: ["React", "前端"],
    views: 15670,
    likes: 489,
    createdAt: "2026-06-13 09:00:00",
    updatedAt: "2026-06-17 22:00:00",
  },
  {
    key: 4,
    id: 1004,
    title: "Kubernetes 微服务部署实战指南",
    type: "article",
    status: "published",
    author: "DevOps 工程师",
    category: "云原生",
    tags: ["Kubernetes", "微服务"],
    views: 9840,
    likes: 312,
    createdAt: "2026-06-12 14:20:00",
    updatedAt: "2026-06-16 16:45:00",
  },
  {
    key: 5,
    id: 1005,
    title: "TypeScript 5.0 泛型高级用法",
    type: "code",
    status: "review",
    author: "TypeScript 专家",
    category: "编程语言",
    tags: ["TypeScript", "泛型"],
    views: 7650,
    likes: 198,
    createdAt: "2026-06-11 11:30:00",
    updatedAt: "2026-06-15 19:20:00",
  },
]

export function ContentListPage() {
  const [data, setData] = useState<Content[]>(mockData)
  const [selectedRowKeys, setSelectedRowKeys] = useState<number[]>([])
  const [searchText, setSearchText] = useState("")
  const [filterType, setFilterType] = useState<string>("all")
  const [filterStatus, setFilterStatus] = useState<string>("all")
  const [isModalOpen, setIsModalOpen] = useState(false)
  const [editingRecord, setEditingRecord] = useState<Content | null>(null)
  const [form] = Form.useForm()

  const handleSearch = (value: string) => {
    setSearchText(value)
    const filtered = mockData.filter(
      (item) =>
        item.title.toLowerCase().includes(value.toLowerCase()) ||
        item.author.toLowerCase().includes(value.toLowerCase())
    )
    setData(filtered)
  }

  const handleFilter = () => {
    let filtered = mockData
    if (filterType !== "all") {
      filtered = filtered.filter((item) => item.type === filterType)
    }
    if (filterStatus !== "all") {
      filtered = filtered.filter((item) => item.status === filterStatus)
    }
    if (searchText) {
      filtered = filtered.filter(
        (item) =>
          item.title.toLowerCase().includes(searchText.toLowerCase()) ||
          item.author.toLowerCase().includes(searchText.toLowerCase())
      )
    }
    setData(filtered)
  }

  const handleAdd = () => {
    setEditingRecord(null)
    form.resetFields()
    setIsModalOpen(true)
  }

  const handleEdit = (record: Content) => {
    setEditingRecord(record)
    form.setFieldsValue(record)
    setIsModalOpen(true)
  }

  const handleDelete = (key: number) => {
    setData(data.filter((item) => item.key !== key))
    message.success("删除成功")
  }

  const handleBatchDelete = () => {
    setData(data.filter((item) => !selectedRowKeys.includes(item.key)))
    setSelectedRowKeys([])
    message.success(`成功删除 ${selectedRowKeys.length} 条内容`)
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
        const newContent: Content = {
          key: Date.now(),
          id: Date.now(),
          ...values,
          views: 0,
          likes: 0,
          createdAt: new Date().toISOString(),
          updatedAt: new Date().toISOString(),
        }
        setData([newContent, ...data])
        message.success("创建成功")
      }
      setIsModalOpen(false)
    })
  }

  const columns: ColumnsType<Content> = [
    {
      title: "ID",
      dataIndex: "id",
      key: "id",
      width: 80,
    },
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
      width: 100,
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
      title: "状态",
      dataIndex: "status",
      key: "status",
      width: 100,
      render: (status) => {
        const statusMap: Record<string, { color: string; text: string }> = {
          published: { color: "success", text: "已发布" },
          draft: { color: "default", text: "草稿" },
          review: { color: "processing", text: "审核中" },
          archived: { color: "warning", text: "已归档" },
        }
        const { color, text } = statusMap[status] || { color: "default", text: status }
        return <Tag color={color}>{text}</Tag>
      },
    },
    {
      title: "作者",
      dataIndex: "author",
      key: "author",
      width: 120,
    },
    {
      title: "分类",
      dataIndex: "category",
      key: "category",
      width: 100,
    },
    {
      title: "标签",
      dataIndex: "tags",
      key: "tags",
      width: 150,
      render: (tags: string[]) => (
        <Space size={[0, 4]} wrap>
          {tags.map((tag) => (
            <Tag key={tag} color="blue">
              {tag}
            </Tag>
          ))}
        </Space>
      ),
    },
    {
      title: "浏览量",
      dataIndex: "views",
      key: "views",
      width: 100,
      sorter: (a, b) => a.views - b.views,
      render: (views) => views.toLocaleString(),
    },
    {
      title: "点赞数",
      dataIndex: "likes",
      key: "likes",
      width: 100,
      sorter: (a, b) => a.likes - b.likes,
      render: (likes) => likes.toLocaleString(),
    },
    {
      title: "更新时间",
      dataIndex: "updatedAt",
      key: "updatedAt",
      width: 160,
    },
    {
      title: "操作",
      key: "action",
      width: 150,
      fixed: "right",
      render: (_, record) => (
        <Space size="small">
          <Tooltip title="查看">
            <Button type="text" icon={<EyeOutlined />} size="small" />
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
          内容管理
        </Title>
        <Space>
          <Button icon={<ImportOutlined />}>导入</Button>
          <Button icon={<ExportOutlined />}>导出</Button>
          <Button type="primary" icon={<PlusOutlined />} onClick={handleAdd}>
            新建内容
          </Button>
        </Space>
      </div>

      <Card>
        <Row gutter={[16, 16]} style={{ marginBottom: 16 }}>
          <Col flex="auto">
            <Space>
              <Input
                placeholder="搜索标题或作者"
                prefix={<SearchOutlined />}
                value={searchText}
                onChange={(e) => handleSearch(e.target.value)}
                style={{ width: 250 }}
              />
              <Select
                value={filterType}
                onChange={(value) => {
                  setFilterType(value)
                  handleFilter()
                }}
                style={{ width: 120 }}
                options={[
                  { value: "all", label: "所有类型" },
                  { value: "article", label: "文章" },
                  { value: "document", label: "文档" },
                  { value: "wiki", label: "Wiki" },
                  { value: "code", label: "代码" },
                ]}
              />
              <Select
                value={filterStatus}
                onChange={(value) => {
                  setFilterStatus(value)
                  handleFilter()
                }}
                style={{ width: 120 }}
                options={[
                  { value: "all", label: "所有状态" },
                  { value: "published", label: "已发布" },
                  { value: "draft", label: "草稿" },
                  { value: "review", label: "审核中" },
                  { value: "archived", label: "已归档" },
                ]}
              />
              <RangePicker style={{ width: 250 }} />
            </Space>
          </Col>
          <Col>
            <Space>
              {selectedRowKeys.length > 0 && (
                <Popconfirm
                  title={`确定要删除选中的 ${selectedRowKeys.length} 条内容吗？`}
                  onConfirm={handleBatchDelete}
                  okText="确定"
                  cancelText="取消"
                >
                  <Button danger icon={<DeleteOutlined />}>
                    批量删除
                  </Button>
                </Popconfirm>
              )}
            </Space>
          </Col>
        </Row>

        <Table
          columns={columns}
          dataSource={data}
          rowSelection={{
            selectedRowKeys,
            onChange: (keys) => setSelectedRowKeys(keys as number[]),
          }}
          scroll={{ x: 1500 }}
          pagination={{
            total: data.length,
            pageSize: 10,
            showSizeChanger: true,
            showQuickJumper: true,
            showTotal: (total) => `共 ${total} 条`,
          }}
        />
      </Card>

      <Modal
        title={editingRecord ? "编辑内容" : "新建内容"}
        open={isModalOpen}
        onOk={handleModalOk}
        onCancel={() => setIsModalOpen(false)}
        width={640}
      >
        <Form form={form} layout="vertical">
          <Form.Item
            name="title"
            label="标题"
            rules={[{ required: true, message: "请输入标题" }]}
          >
            <Input placeholder="请输入标题" />
          </Form.Item>
          <Row gutter={16}>
            <Col span={12}>
              <Form.Item
                name="type"
                label="类型"
                rules={[{ required: true, message: "请选择类型" }]}
              >
                <Select
                  placeholder="请选择类型"
                  options={[
                    { value: "article", label: "文章" },
                    { value: "document", label: "文档" },
                    { value: "wiki", label: "Wiki" },
                    { value: "code", label: "代码" },
                  ]}
                />
              </Form.Item>
            </Col>
            <Col span={12}>
              <Form.Item
                name="status"
                label="状态"
                rules={[{ required: true, message: "请选择状态" }]}
              >
                <Select
                  placeholder="请选择状态"
                  options={[
                    { value: "draft", label: "草稿" },
                    { value: "review", label: "审核中" },
                    { value: "published", label: "已发布" },
                    { value: "archived", label: "已归档" },
                  ]}
                />
              </Form.Item>
            </Col>
          </Row>
          <Row gutter={16}>
            <Col span={12}>
              <Form.Item
                name="author"
                label="作者"
                rules={[{ required: true, message: "请输入作者" }]}
              >
                <Input placeholder="请输入作者" />
              </Form.Item>
            </Col>
            <Col span={12}>
              <Form.Item
                name="category"
                label="分类"
                rules={[{ required: true, message: "请选择分类" }]}
              >
                <Select
                  placeholder="请选择分类"
                  options={[
                    { value: "编程语言", label: "编程语言" },
                    { value: "前端开发", label: "前端开发" },
                    { value: "后端开发", label: "后端开发" },
                    { value: "搜索引擎", label: "搜索引擎" },
                    { value: "云原生", label: "云原生" },
                  ]}
                />
              </Form.Item>
            </Col>
          </Row>
          <Form.Item name="tags" label="标签">
            <Select
              mode="tags"
              placeholder="请输入标签"
              options={[
                { value: "Go", label: "Go" },
                { value: "React", label: "React" },
                { value: "Elasticsearch", label: "Elasticsearch" },
                { value: "Kubernetes", label: "Kubernetes" },
                { value: "TypeScript", label: "TypeScript" },
              ]}
            />
          </Form.Item>
        </Form>
      </Modal>
    </div>
  )
}

export default ContentListPage