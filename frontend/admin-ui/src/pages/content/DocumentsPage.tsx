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
  Upload,
  Progress,
} from "antd"
import {
  PlusOutlined,
  EditOutlined,
  DeleteOutlined,
  UploadOutlined,
  FilePdfOutlined,
  FileWordOutlined,
  FileExcelOutlined,
  FileMarkdownOutlined,
  FileUnknownOutlined,
  DownloadOutlined,
  EyeOutlined,
} from "@ant-design/icons"
import type { ColumnsType } from "antd/es/table"

const { Title, Text } = Typography

interface Document {
  key: number
  id: number
  name: string
  type: string
  size: number
  status: string
  uploadTime: string
  uploader: string
  downloads: number
}

const mockDocuments: Document[] = [
  {
    key: 1,
    id: 1001,
    name: "Go 语言高级编程.pdf",
    type: "pdf",
    size: 15728640,
    status: "indexed",
    uploadTime: "2026-06-15 10:00:00",
    uploader: "Go 语言专家",
    downloads: 234,
  },
  {
    key: 2,
    id: 1002,
    name: "Elasticsearch 实战指南.docx",
    type: "docx",
    size: 8945678,
    status: "indexed",
    uploadTime: "2026-06-14 15:30:00",
    uploader: "搜索引擎专家",
    downloads: 156,
  },
  {
    key: 3,
    id: 1003,
    name: "React 最佳实践.md",
    type: "md",
    size: 524288,
    status: "processing",
    uploadTime: "2026-06-13 09:00:00",
    uploader: "前端架构师",
    downloads: 89,
  },
  {
    key: 4,
    id: 1004,
    name: "Kubernetes 部署手册.pdf",
    type: "pdf",
    size: 25690112,
    status: "indexed",
    uploadTime: "2026-06-12 14:20:00",
    uploader: "DevOps 工程师",
    downloads: 312,
  },
  {
    key: 5,
    id: 1005,
    name: "TypeScript 类型系统.xlsx",
    type: "xlsx",
    size: 3145728,
    status: "failed",
    uploadTime: "2026-06-11 11:30:00",
    uploader: "TypeScript 专家",
    downloads: 45,
  },
]

const getFileIcon = (type: string) => {
  switch (type) {
    case "pdf":
      return <FilePdfOutlined style={{ color: "#ff4d4f" }} />
    case "docx":
    case "doc":
      return <FileWordOutlined style={{ color: "#1890ff" }} />
    case "xlsx":
    case "xls":
      return <FileExcelOutlined style={{ color: "#52c41a" }} />
    case "md":
      return <FileMarkdownOutlined style={{ color: "#722ed1" }} />
    default:
      return <FileUnknownOutlined style={{ color: "#8c8c8c" }} />
  }
}

const formatFileSize = (bytes: number) => {
  if (bytes === 0) return "0 Bytes"
  const k = 1024
  const sizes = ["Bytes", "KB", "MB", "GB"]
  const i = Math.floor(Math.log(bytes) / Math.log(k))
  return parseFloat((bytes / Math.pow(k, i)).toFixed(2)) + " " + sizes[i]
}

export function DocumentsPage() {
  const [data, setData] = useState<Document[]>(mockDocuments)
  const [isModalOpen, setIsModalOpen] = useState(false)
  const [form] = Form.useForm()

  const handleUpload = () => {
    setIsModalOpen(true)
  }

  const handleDelete = (key: number) => {
    setData(data.filter((item) => item.key !== key))
    message.success("删除成功")
  }

  const handleReindex = (key: number) => {
    setData(
      data.map((item) =>
        item.key === key ? { ...item, status: "processing" } : item
      )
    )
    message.success("开始重新索引")
  }

  const columns: ColumnsType<Document> = [
    {
      title: "文件名",
      dataIndex: "name",
      key: "name",
      render: (text, record) => (
        <Space>
          {getFileIcon(record.type)}
          <Text strong>{text}</Text>
        </Space>
      ),
    },
    {
      title: "类型",
      dataIndex: "type",
      key: "type",
      width: 80,
      render: (type) => <Tag>{type.toUpperCase()}</Tag>,
    },
    {
      title: "大小",
      dataIndex: "size",
      key: "size",
      width: 100,
      render: (size) => formatFileSize(size),
    },
    {
      title: "状态",
      dataIndex: "status",
      key: "status",
      width: 100,
      render: (status) => {
        const statusMap: Record<string, { color: string; text: string }> = {
          indexed: { color: "success", text: "已索引" },
          processing: { color: "processing", text: "处理中" },
          failed: { color: "error", text: "失败" },
          pending: { color: "default", text: "待处理" },
        }
        const { color, text } = statusMap[status] || { color: "default", text: status }
        return <Tag color={color}>{text}</Tag>
      },
    },
    {
      title: "上传者",
      dataIndex: "uploader",
      key: "uploader",
      width: 120,
    },
    {
      title: "下载次数",
      dataIndex: "downloads",
      key: "downloads",
      width: 100,
      sorter: (a, b) => a.downloads - b.downloads,
    },
    {
      title: "上传时间",
      dataIndex: "uploadTime",
      key: "uploadTime",
      width: 160,
    },
    {
      title: "操作",
      key: "action",
      width: 150,
      render: (_, record) => (
        <Space size="small">
          <Tooltip title="预览">
            <Button type="text" icon={<EyeOutlined />} size="small" />
          </Tooltip>
          <Tooltip title="下载">
            <Button type="text" icon={<DownloadOutlined />} size="small" />
          </Tooltip>
          <Tooltip title="重新索引">
            <Button
              type="text"
              icon={<UploadOutlined />}
              size="small"
              onClick={() => handleReindex(record.key)}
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
          文档管理
        </Title>
        <Space>
          <Input.Search placeholder="搜索文档" style={{ width: 250 }} />
          <Button type="primary" icon={<UploadOutlined />} onClick={handleUpload}>
            上传文档
          </Button>
        </Space>
      </div>

      <Card>
        <div style={{ marginBottom: 16 }}>
          <Space>
            <Text>支持格式：</Text>
            <Tag color="red">PDF</Tag>
            <Tag color="blue">DOCX</Tag>
            <Tag color="green">XLSX</Tag>
            <Tag color="purple">Markdown</Tag>
            <Tag color="orange">TXT</Tag>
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
        title="上传文档"
        open={isModalOpen}
        onCancel={() => setIsModalOpen(false)}
        footer={null}
        width={600}
      >
        <Form form={form} layout="vertical">
          <Form.Item label="选择文件">
            <Upload.Dragger
              name="file"
              multiple={true}
              action="/api/upload"
              accept=".pdf,.doc,.docx,.xlsx,.xls,.md,.txt"
              onChange={(info) => {
                if (info.file.status === "done") {
                  message.success(`${info.file.name} 上传成功`)
                } else if (info.file.status === "error") {
                  message.error(`${info.file.name} 上传失败`)
                }
              }}
            >
              <p className="ant-upload-drag-icon">
                <UploadOutlined />
              </p>
              <p className="ant-upload-text">点击或拖拽文件到此区域上传</p>
              <p className="ant-upload-hint">
                支持 PDF、Word、Excel、Markdown、TXT 等格式
              </p>
            </Upload.Dragger>
          </Form.Item>
          <Form.Item name="category" label="分类">
            <Input placeholder="请输入文档分类" />
          </Form.Item>
          <Form.Item name="tags" label="标签">
            <Input placeholder="请输入标签，用逗号分隔" />
          </Form.Item>
          <Form.Item name="description" label="描述">
            <Input.TextArea placeholder="请输入文档描述" rows={3} />
          </Form.Item>
        </Form>
      </Modal>
    </div>
  )
}

export default DocumentsPage