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
  Row,
  Col,
  Select,
  Switch,
} from "antd"
import {
  PlusOutlined,
  EditOutlined,
  DeleteOutlined,
  SearchOutlined,
  FilterOutlined,
  ExportOutlined,
  ImportOutlined,
  StarOutlined,
  StarFilled,
} from "@ant-design/icons"
import type { ColumnsType } from "antd/es/table"

const { Title, Text } = Typography

interface Keyword {
  key: number
  id: number
  keyword: string
  category: string
  status: string
  isHot: boolean
  searchCount: number
  synonyms: string[]
  createdAt: string
}

const mockKeywords: Keyword[] = [
  {
    key: 1,
    id: 1001,
    keyword: "Go",
    category: "编程语言",
    status: "active",
    isHot: true,
    searchCount: 1560,
    synonyms: ["Golang", "Go语言"],
    createdAt: "2026-01-15 10:00:00",
  },
  {
    key: 2,
    id: 1002,
    keyword: "Elasticsearch",
    category: "搜索引擎",
    status: "active",
    isHot: true,
    searchCount: 1234,
    synonyms: ["ES", "Elastic"],
    createdAt: "2026-01-20 14:30:00",
  },
  {
    key: 3,
    id: 1003,
    keyword: "React",
    category: "前端框架",
    status: "active",
    isHot: true,
    searchCount: 987,
    synonyms: ["ReactJS"],
    createdAt: "2026-01-25 09:15:00",
  },
  {
    key: 4,
    id: 1004,
    keyword: "Kubernetes",
    category: "容器编排",
    status: "active",
    isHot: false,
    searchCount: 876,
    synonyms: ["K8s"],
    createdAt: "2026-02-01 11:00:00",
  },
  {
    key: 5,
    id: 1005,
    keyword: "TypeScript",
    category: "编程语言",
    status: "active",
    isHot: false,
    searchCount: 654,
    synonyms: ["TS"],
    createdAt: "2026-02-05 16:45:00",
  },
  {
    key: 6,
    id: 1006,
    keyword: "Redis",
    category: "数据库",
    status: "active",
    isHot: false,
    searchCount: 543,
    synonyms: [],
    createdAt: "2026-02-10 13:20:00",
  },
  {
    key: 7,
    id: 1007,
    keyword: "Docker",
    category: "容器化",
    status: "active",
    isHot: false,
    searchCount: 432,
    synonyms: ["容器"],
    createdAt: "2026-02-15 15:30:00",
  },
  {
    key: 8,
    id: 1008,
    keyword: "微服务",
    category: "架构模式",
    status: "active",
    isHot: false,
    searchCount: 321,
    synonyms: ["Microservices"],
    createdAt: "2026-02-20 10:45:00",
  },
]

export function KeywordsPage() {
  const [data, setData] = useState<Keyword[]>(mockKeywords)
  const [selectedRowKeys, setSelectedRowKeys] = useState<number[]>([])
  const [searchText, setSearchText] = useState("")
  const [filterCategory, setFilterCategory] = useState<string>("all")
  const [isModalOpen, setIsModalOpen] = useState(false)
  const [editingRecord, setEditingRecord] = useState<Keyword | null>(null)
  const [form] = Form.useForm()

  const handleSearch = (value: string) => {
    setSearchText(value)
    const filtered = mockKeywords.filter((item) =>
      item.keyword.toLowerCase().includes(value.toLowerCase())
    )
    setData(filtered)
  }

  const handleFilter = () => {
    let filtered = mockKeywords
    if (filterCategory !== "all") {
      filtered = filtered.filter((item) => item.category === filterCategory)
    }
    if (searchText) {
      filtered = filtered.filter((item) =>
        item.keyword.toLowerCase().includes(searchText.toLowerCase())
      )
    }
    setData(filtered)
  }

  const handleAdd = () => {
    setEditingRecord(null)
    form.resetFields()
    setIsModalOpen(true)
  }

  const handleEdit = (record: Keyword) => {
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
    message.success(`成功删除 ${selectedRowKeys.length} 个关键词`)
  }

  const handleToggleHot = (key: number) => {
    setData(
      data.map((item) =>
        item.key === key ? { ...item, isHot: !item.isHot } : item
      )
    )
    message.success("更新成功")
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
        const newKeyword: Keyword = {
          key: Date.now(),
          id: Date.now(),
          ...values,
          isHot: false,
          searchCount: 0,
          createdAt: new Date().toISOString(),
        }
        setData([newKeyword, ...data])
        message.success("创建成功")
      }
      setIsModalOpen(false)
    })
  }

  const columns: ColumnsType<Keyword> = [
    {
      title: "关键词",
      dataIndex: "keyword",
      key: "keyword",
      render: (text, record) => (
        <Space>
          {record.isHot ? (
            <StarFilled style={{ color: "#faad14" }} />
          ) : (
            <StarOutlined style={{ color: "#8c8c8c" }} />
          )}
          <Text strong>{text}</Text>
        </Space>
      ),
    },
    {
      title: "分类",
      dataIndex: "category",
      key: "category",
      width: 120,
      render: (category) => <Tag color="blue">{category}</Tag>,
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
      title: "热门",
      dataIndex: "isHot",
      key: "isHot",
      width: 80,
      render: (isHot, record) => (
        <Switch
          checked={isHot}
          onChange={() => handleToggleHot(record.key)}
          checkedChildren={<StarFilled />}
          unCheckedChildren={<StarOutlined />}
        />
      ),
    },
    {
      title: "搜索次数",
      dataIndex: "searchCount",
      key: "searchCount",
      width: 100,
      sorter: (a, b) => a.searchCount - b.searchCount,
      render: (count) => count.toLocaleString(),
    },
    {
      title: "同义词",
      dataIndex: "synonyms",
      key: "synonyms",
      width: 200,
      render: (synonyms: string[]) => (
        <Space size={[0, 4]} wrap>
          {synonyms.map((syn) => (
            <Tag key={syn}>{syn}</Tag>
          ))}
          {synonyms.length === 0 && <Text type="secondary">-</Text>}
        </Space>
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
          搜索词管理
        </Title>
        <Space>
          <Button icon={<ImportOutlined />}>导入</Button>
          <Button icon={<ExportOutlined />}>导出</Button>
          <Button type="primary" icon={<PlusOutlined />} onClick={handleAdd}>
            新建关键词
          </Button>
        </Space>
      </div>

      <Card>
        <Row gutter={[16, 16]} style={{ marginBottom: 16 }}>
          <Col flex="auto">
            <Space>
              <Input
                placeholder="搜索关键词"
                prefix={<SearchOutlined />}
                value={searchText}
                onChange={(e) => handleSearch(e.target.value)}
                style={{ width: 250 }}
              />
              <Select
                value={filterCategory}
                onChange={(value) => {
                  setFilterCategory(value)
                  handleFilter()
                }}
                style={{ width: 120 }}
                options={[
                  { value: "all", label: "所有分类" },
                  { value: "编程语言", label: "编程语言" },
                  { value: "搜索引擎", label: "搜索引擎" },
                  { value: "前端框架", label: "前端框架" },
                  { value: "容器编排", label: "容器编排" },
                  { value: "数据库", label: "数据库" },
                  { value: "容器化", label: "容器化" },
                  { value: "架构模式", label: "架构模式" },
                ]}
              />
            </Space>
          </Col>
          <Col>
            <Space>
              {selectedRowKeys.length > 0 && (
                <Popconfirm
                  title={`确定要删除选中的 ${selectedRowKeys.length} 个关键词吗？`}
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
        title={editingRecord ? "编辑关键词" : "新建关键词"}
        open={isModalOpen}
        onOk={handleModalOk}
        onCancel={() => setIsModalOpen(false)}
        width={640}
      >
        <Form form={form} layout="vertical">
          <Form.Item
            name="keyword"
            label="关键词"
            rules={[{ required: true, message: "请输入关键词" }]}
          >
            <Input placeholder="请输入关键词" />
          </Form.Item>
          <Form.Item
            name="category"
            label="分类"
            rules={[{ required: true, message: "请选择分类" }]}
          >
            <Select
              placeholder="请选择分类"
              options={[
                { value: "编程语言", label: "编程语言" },
                { value: "搜索引擎", label: "搜索引擎" },
                { value: "前端框架", label: "前端框架" },
                { value: "容器编排", label: "容器编排" },
                { value: "数据库", label: "数据库" },
                { value: "容器化", label: "容器化" },
                { value: "架构模式", label: "架构模式" },
              ]}
            />
          </Form.Item>
          <Form.Item name="synonyms" label="同义词">
            <Select
              mode="tags"
              placeholder="请输入同义词"
              options={[
                { value: "Golang", label: "Golang" },
                { value: "ES", label: "ES" },
                { value: "ReactJS", label: "ReactJS" },
                { value: "K8s", label: "K8s" },
                { value: "TS", label: "TS" },
              ]}
            />
          </Form.Item>
          <Form.Item name="status" label="状态">
            <Select
              placeholder="请选择状态"
              options={[
                { value: "active", label: "启用" },
                { value: "inactive", label: "禁用" },
              ]}
            />
          </Form.Item>
        </Form>
      </Modal>
    </div>
  )
}

export default KeywordsPage