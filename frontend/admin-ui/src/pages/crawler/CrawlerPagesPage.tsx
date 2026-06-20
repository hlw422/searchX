import { useState } from "react"
import {
  Table,
  Card,
  Button,
  Space,
  Tag,
  Input,
  Typography,
  Tooltip,
  Row,
  Col,
  Select,
  DatePicker,
} from "antd"
import {
  EyeOutlined,
  LinkOutlined,
  FileTextOutlined,
  ClockCircleOutlined,
  CheckCircleOutlined,
  ExclamationCircleOutlined,
  SearchOutlined,
} from "@ant-design/icons"
import type { ColumnsType } from "antd/es/table"

const { Title, Text } = Typography
const { RangePicker } = DatePicker

interface CrawlPage {
  key: number
  id: number
  url: string
  title: string
  status: string
  httpCode: number
  contentLength: number
  crawledAt: string
  taskId: number
  taskName: string
}

const mockPages: CrawlPage[] = [
  {
    key: 1,
    id: 1001,
    url: "https://go.dev/doc/",
    title: "Go 语言官方文档",
    status: "success",
    httpCode: 200,
    contentLength: 45678,
    crawledAt: "2026-06-18 22:30:00",
    taskId: 1001,
    taskName: "Go 语言官方文档",
  },
  {
    key: 2,
    id: 1002,
    url: "https://go.dev/doc/effective_go",
    title: "Effective Go",
    status: "success",
    httpCode: 200,
    contentLength: 78901,
    crawledAt: "2026-06-18 22:31:00",
    taskId: 1001,
    taskName: "Go 语言官方文档",
  },
  {
    key: 3,
    id: 1003,
    url: "https://www.elastic.co/guide/",
    title: "Elasticsearch 官方文档",
    status: "success",
    httpCode: 200,
    contentLength: 56789,
    crawledAt: "2026-06-18 20:15:00",
    taskId: 1002,
    taskName: "Elasticsearch 官方文档",
  },
  {
    key: 4,
    id: 1004,
    url: "https://react.dev/",
    title: "React 官方文档",
    status: "success",
    httpCode: 200,
    contentLength: 34567,
    crawledAt: "2026-06-18 18:45:00",
    taskId: 1003,
    taskName: "React 官方文档",
  },
  {
    key: 5,
    id: 1005,
    url: "https://kubernetes.io/docs/",
    title: "Kubernetes 官方文档",
    status: "failed",
    httpCode: 403,
    contentLength: 0,
    crawledAt: "2026-06-17 16:30:00",
    taskId: 1004,
    taskName: "Kubernetes 官方文档",
  },
  {
    key: 6,
    id: 1006,
    url: "https://www.typescriptlang.org/docs/",
    title: "TypeScript 官方文档",
    status: "success",
    httpCode: 200,
    contentLength: 23456,
    crawledAt: "2026-06-17 16:31:00",
    taskId: 1005,
    taskName: "TypeScript 官方文档",
  },
]

export function CrawlerPagesPage() {
  const [data, setData] = useState<CrawlPage[]>(mockPages)
  const [searchText, setSearchText] = useState("")
  const [filterStatus, setFilterStatus] = useState<string>("all")
  const [filterTask, setFilterTask] = useState<string>("all")

  const handleSearch = (value: string) => {
    setSearchText(value)
    const filtered = mockPages.filter(
      (item) =>
        item.title.toLowerCase().includes(value.toLowerCase()) ||
        item.url.toLowerCase().includes(value.toLowerCase())
    )
    setData(filtered)
  }

  const handleFilter = () => {
    let filtered = mockPages
    if (filterStatus !== "all") {
      filtered = filtered.filter((item) => item.status === filterStatus)
    }
    if (filterTask !== "all") {
      filtered = filtered.filter((item) => item.taskId.toString() === filterTask)
    }
    if (searchText) {
      filtered = filtered.filter(
        (item) =>
          item.title.toLowerCase().includes(searchText.toLowerCase()) ||
          item.url.toLowerCase().includes(searchText.toLowerCase())
      )
    }
    setData(filtered)
  }

  const formatFileSize = (bytes: number) => {
    if (bytes === 0) return "0 Bytes"
    const k = 1024
    const sizes = ["Bytes", "KB", "MB", "GB"]
    const i = Math.floor(Math.log(bytes) / Math.log(k))
    return parseFloat((bytes / Math.pow(k, i)).toFixed(2)) + " " + sizes[i]
  }

  const columns: ColumnsType<CrawlPage> = [
    {
      title: "页面信息",
      key: "page",
      render: (_, record) => (
        <Space>
          <FileTextOutlined style={{ color: "#1890ff" }} />
          <div>
            <div>
              <Text strong>{record.title}</Text>
            </div>
            <div>
              <Text type="secondary" style={{ fontSize: 12 }}>
                <LinkOutlined /> {record.url}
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
        <Tag
          icon={
            status === "success" ? (
              <CheckCircleOutlined />
            ) : (
              <ExclamationCircleOutlined />
            )
          }
          color={status === "success" ? "success" : "error"}
        >
          {status === "success" ? "成功" : "失败"}
        </Tag>
      ),
    },
    {
      title: "HTTP 状态码",
      dataIndex: "httpCode",
      key: "httpCode",
      width: 120,
      render: (code) => (
        <Tag color={code === 200 ? "success" : code === 403 ? "warning" : "error"}>
          {code}
        </Tag>
      ),
    },
    {
      title: "内容大小",
      dataIndex: "contentLength",
      key: "contentLength",
      width: 120,
      render: (size) => formatFileSize(size),
    },
    {
      title: "所属任务",
      dataIndex: "taskName",
      key: "taskName",
      width: 150,
    },
    {
      title: "抓取时间",
      dataIndex: "crawledAt",
      key: "crawledAt",
      width: 160,
      render: (time) => (
        <Space>
          <ClockCircleOutlined />
          <Text>{time}</Text>
        </Space>
      ),
    },
    {
      title: "操作",
      key: "action",
      width: 100,
      render: (_, record) => (
        <Space size="small">
          <Tooltip title="查看">
            <Button type="text" icon={<EyeOutlined />} size="small" />
          </Tooltip>
          <Tooltip title="访问原页面">
            <Button
              type="text"
              icon={<LinkOutlined />}
              size="small"
              onClick={() => window.open(record.url, "_blank")}
            />
          </Tooltip>
        </Space>
      ),
    },
  ]

  return (
    <div>
      <div style={{ marginBottom: 24 }}>
        <Title level={4} style={{ margin: 0 }}>
          抓取记录
        </Title>
      </div>

      <Card>
        <Row gutter={[16, 16]} style={{ marginBottom: 16 }}>
          <Col flex="auto">
            <Space>
              <Input
                placeholder="搜索页面标题或URL"
                prefix={<SearchOutlined />}
                value={searchText}
                onChange={(e) => handleSearch(e.target.value)}
                style={{ width: 300 }}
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
                  { value: "success", label: "成功" },
                  { value: "failed", label: "失败" },
                ]}
              />
              <Select
                value={filterTask}
                onChange={(value) => {
                  setFilterTask(value)
                  handleFilter()
                }}
                style={{ width: 150 }}
                options={[
                  { value: "all", label: "所有任务" },
                  { value: "1001", label: "Go 语言官方文档" },
                  { value: "1002", label: "Elasticsearch 官方文档" },
                  { value: "1003", label: "React 官方文档" },
                  { value: "1004", label: "Kubernetes 官方文档" },
                  { value: "1005", label: "TypeScript 官方文档" },
                ]}
              />
              <RangePicker style={{ width: 250 }} />
            </Space>
          </Col>
        </Row>

        <Table
          columns={columns}
          dataSource={data}
          pagination={{
            total: data.length,
            pageSize: 10,
            showSizeChanger: true,
            showQuickJumper: true,
            showTotal: (total) => `共 ${total} 条`,
          }}
        />
      </Card>
    </div>
  )
}

export default CrawlerPagesPage