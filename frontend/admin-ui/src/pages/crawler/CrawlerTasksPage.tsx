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
  Select,
  DatePicker,
} from "antd"
import {
  PlusOutlined,
  EditOutlined,
  DeleteOutlined,
  PlayCircleOutlined,
  PauseCircleOutlined,
  StopOutlined,
  EyeOutlined,
  SettingOutlined,
  RobotOutlined,
  SearchOutlined,
} from "@ant-design/icons"
import type { ColumnsType } from "antd/es/table"

const { Title, Text } = Typography
const { RangePicker } = DatePicker

interface CrawlTask {
  key: number
  id: number
  name: string
  url: string
  type: string
  status: string
  progress: number
  pagesCount: number
  lastRun: string
  nextRun: string
  createdAt: string
}

const mockTasks: CrawlTask[] = [
  {
    key: 1,
    id: 1001,
    name: "Go 语言官方文档",
    url: "https://go.dev/doc/",
    type: "website",
    status: "running",
    progress: 78,
    pagesCount: 156,
    lastRun: "2026-06-18 22:30:00",
    nextRun: "2026-06-19 22:30:00",
    createdAt: "2026-01-15 10:00:00",
  },
  {
    key: 2,
    id: 1002,
    name: "Elasticsearch 官方文档",
    url: "https://www.elastic.co/guide/",
    type: "website",
    status: "completed",
    progress: 100,
    pagesCount: 234,
    lastRun: "2026-06-18 20:15:00",
    nextRun: "2026-06-19 20:15:00",
    createdAt: "2026-01-20 14:30:00",
  },
  {
    key: 3,
    id: 1003,
    name: "React 官方文档",
    url: "https://react.dev/",
    type: "website",
    status: "paused",
    progress: 45,
    pagesCount: 89,
    lastRun: "2026-06-18 18:45:00",
    nextRun: "-",
    createdAt: "2026-01-25 09:15:00",
  },
  {
    key: 4,
    id: 1004,
    name: "Kubernetes 官方文档",
    url: "https://kubernetes.io/docs/",
    type: "website",
    status: "scheduled",
    progress: 0,
    pagesCount: 0,
    lastRun: "-",
    nextRun: "2026-06-19 10:00:00",
    createdAt: "2026-02-01 11:00:00",
  },
  {
    key: 5,
    id: 1005,
    name: "TypeScript 官方文档",
    url: "https://www.typescriptlang.org/docs/",
    type: "website",
    status: "failed",
    progress: 23,
    pagesCount: 45,
    lastRun: "2026-06-17 16:30:00",
    nextRun: "-",
    createdAt: "2026-02-05 16:45:00",
  },
]

export function CrawlerTasksPage() {
  const [data, setData] = useState<CrawlTask[]>(mockTasks)
  const [selectedRowKeys, setSelectedRowKeys] = useState<number[]>([])
  const [searchText, setSearchText] = useState("")
  const [filterStatus, setFilterStatus] = useState<string>("all")
  const [isModalOpen, setIsModalOpen] = useState(false)
  const [editingRecord, setEditingRecord] = useState<CrawlTask | null>(null)
  const [form] = Form.useForm()

  const handleSearch = (value: string) => {
    setSearchText(value)
    const filtered = mockTasks.filter((item) =>
      item.name.toLowerCase().includes(value.toLowerCase())
    )
    setData(filtered)
  }

  const handleFilter = () => {
    let filtered = mockTasks
    if (filterStatus !== "all") {
      filtered = filtered.filter((item) => item.status === filterStatus)
    }
    if (searchText) {
      filtered = filtered.filter((item) =>
        item.name.toLowerCase().includes(searchText.toLowerCase())
      )
    }
    setData(filtered)
  }

  const handleAdd = () => {
    setEditingRecord(null)
    form.resetFields()
    setIsModalOpen(true)
  }

  const handleEdit = (record: CrawlTask) => {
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
    message.success(`成功删除 ${selectedRowKeys.length} 个任务`)
  }

  const handleStart = (key: number) => {
    setData(
      data.map((item) =>
        item.key === key ? { ...item, status: "running" } : item
      )
    )
    message.success("任务已启动")
  }

  const handlePause = (key: number) => {
    setData(
      data.map((item) =>
        item.key === key ? { ...item, status: "paused" } : item
      )
    )
    message.success("任务已暂停")
  }

  const handleStop = (key: number) => {
    setData(
      data.map((item) =>
        item.key === key ? { ...item, status: "stopped" } : item
      )
    )
    message.success("任务已停止")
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
        const newTask: CrawlTask = {
          key: Date.now(),
          id: Date.now(),
          ...values,
          status: "scheduled",
          progress: 0,
          pagesCount: 0,
          lastRun: "-",
          nextRun: "-",
          createdAt: new Date().toISOString(),
        }
        setData([newTask, ...data])
        message.success("创建成功")
      }
      setIsModalOpen(false)
    })
  }

  const getStatusTag = (status: string) => {
    const statusMap: Record<string, { color: string; text: string }> = {
      running: { color: "processing", text: "运行中" },
      completed: { color: "success", text: "已完成" },
      paused: { color: "warning", text: "已暂停" },
      scheduled: { color: "default", text: "待执行" },
      failed: { color: "error", text: "失败" },
      stopped: { color: "default", text: "已停止" },
    }
    const { color, text } = statusMap[status] || { color: "default", text: status }
    return <Tag color={color}>{text}</Tag>
  }

  const columns: ColumnsType<CrawlTask> = [
    {
      title: "任务名称",
      dataIndex: "name",
      key: "name",
      render: (text, record) => (
        <Space>
          <RobotOutlined style={{ color: "#1890ff" }} />
          <div>
            <div>
              <Text strong>{text}</Text>
            </div>
            <div>
              <Text type="secondary" style={{ fontSize: 12 }}>
                {record.url}
              </Text>
            </div>
          </div>
        </Space>
      ),
    },
    {
      title: "类型",
      dataIndex: "type",
      key: "type",
      width: 100,
      render: (type) => <Tag>{type}</Tag>,
    },
    {
      title: "状态",
      dataIndex: "status",
      key: "status",
      width: 100,
      render: (status) => getStatusTag(status),
    },
    {
      title: "进度",
      dataIndex: "progress",
      key: "progress",
      width: 150,
      render: (progress, record) => (
        <Progress
          percent={progress}
          size="small"
          status={record.status === "failed" ? "exception" : undefined}
        />
      ),
    },
    {
      title: "页面数",
      dataIndex: "pagesCount",
      key: "pagesCount",
      width: 100,
      sorter: (a, b) => a.pagesCount - b.pagesCount,
    },
    {
      title: "最后运行",
      dataIndex: "lastRun",
      key: "lastRun",
      width: 160,
    },
    {
      title: "下次运行",
      dataIndex: "nextRun",
      key: "nextRun",
      width: 160,
    },
    {
      title: "操作",
      key: "action",
      width: 180,
      render: (_, record) => (
        <Space size="small">
          {record.status === "running" ? (
            <>
              <Tooltip title="暂停">
                <Button
                  type="text"
                  icon={<PauseCircleOutlined />}
                  size="small"
                  onClick={() => handlePause(record.key)}
                />
              </Tooltip>
              <Tooltip title="停止">
                <Button
                  type="text"
                  icon={<StopOutlined />}
                  size="small"
                  onClick={() => handleStop(record.key)}
                />
              </Tooltip>
            </>
          ) : (
            <Tooltip title="启动">
              <Button
                type="text"
                icon={<PlayCircleOutlined />}
                size="small"
                onClick={() => handleStart(record.key)}
              />
            </Tooltip>
          )}
          <Tooltip title="查看页面">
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
          爬虫任务
        </Title>
        <Space>
          <Button type="primary" icon={<PlusOutlined />} onClick={handleAdd}>
            新建任务
          </Button>
        </Space>
      </div>

      <Card>
        <Row gutter={[16, 16]} style={{ marginBottom: 16 }}>
          <Col flex="auto">
            <Space>
              <Input
                placeholder="搜索任务名称"
                prefix={<SearchOutlined />}
                value={searchText}
                onChange={(e) => handleSearch(e.target.value)}
                style={{ width: 250 }}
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
                  { value: "running", label: "运行中" },
                  { value: "completed", label: "已完成" },
                  { value: "paused", label: "已暂停" },
                  { value: "scheduled", label: "待执行" },
                  { value: "failed", label: "失败" },
                ]}
              />
              <RangePicker style={{ width: 250 }} />
            </Space>
          </Col>
          <Col>
            <Space>
              {selectedRowKeys.length > 0 && (
                <Popconfirm
                  title={`确定要删除选中的 ${selectedRowKeys.length} 个任务吗？`}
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
        title={editingRecord ? "编辑任务" : "新建任务"}
        open={isModalOpen}
        onOk={handleModalOk}
        onCancel={() => setIsModalOpen(false)}
        width={640}
      >
        <Form form={form} layout="vertical">
          <Form.Item
            name="name"
            label="任务名称"
            rules={[{ required: true, message: "请输入任务名称" }]}
          >
            <Input placeholder="请输入任务名称" />
          </Form.Item>
          <Form.Item
            name="url"
            label="目标URL"
            rules={[{ required: true, message: "请输入目标URL" }]}
          >
            <Input placeholder="请输入目标URL" />
          </Form.Item>
          <Form.Item
            name="type"
            label="类型"
            rules={[{ required: true, message: "请选择类型" }]}
          >
            <Select
              placeholder="请选择类型"
              options={[
                { value: "website", label: "网站" },
                { value: "sitemap", label: "Sitemap" },
                { value: "rss", label: "RSS" },
                { value: "api", label: "API" },
              ]}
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

export default CrawlerTasksPage