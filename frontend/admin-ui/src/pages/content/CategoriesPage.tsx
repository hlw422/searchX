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
  Tree,
  Row,
  Col,
  Tooltip,
} from "antd"
import {
  PlusOutlined,
  EditOutlined,
  DeleteOutlined,
  FolderOutlined,
  FolderOpenOutlined,
} from "@ant-design/icons"
import type { ColumnsType } from "antd/es/table"

const { Title, Text } = Typography

interface Category {
  key: number
  id: number
  name: string
  slug: string
  description: string
  parentId: number | null
  contentCount: number
  status: string
  createdAt: string
}

const mockCategories: Category[] = [
  {
    key: 1,
    id: 1,
    name: "编程语言",
    slug: "programming-languages",
    description: "各种编程语言的学习资料",
    parentId: null,
    contentCount: 156,
    status: "active",
    createdAt: "2026-01-15 10:00:00",
  },
  {
    key: 2,
    id: 2,
    name: "Go",
    slug: "go",
    description: "Go 语言相关文章",
    parentId: 1,
    contentCount: 89,
    status: "active",
    createdAt: "2026-01-20 14:30:00",
  },
  {
    key: 3,
    id: 3,
    name: "Python",
    slug: "python",
    description: "Python 语言相关文章",
    parentId: 1,
    contentCount: 67,
    status: "active",
    createdAt: "2026-01-25 09:15:00",
  },
  {
    key: 4,
    id: 4,
    name: "前端开发",
    slug: "frontend",
    description: "前端开发技术",
    parentId: null,
    contentCount: 234,
    status: "active",
    createdAt: "2026-02-01 11:00:00",
  },
  {
    key: 5,
    id: 5,
    name: "React",
    slug: "react",
    description: "React 框架相关文章",
    parentId: 4,
    contentCount: 123,
    status: "active",
    createdAt: "2026-02-05 16:45:00",
  },
  {
    key: 6,
    id: 6,
    name: "搜索引擎",
    slug: "search-engine",
    description: "搜索引擎技术",
    parentId: null,
    contentCount: 78,
    status: "active",
    createdAt: "2026-02-10 13:20:00",
  },
]

export function CategoriesPage() {
  const [data, setData] = useState<Category[]>(mockCategories)
  const [isModalOpen, setIsModalOpen] = useState(false)
  const [editingRecord, setEditingRecord] = useState<Category | null>(null)
  const [form] = Form.useForm()

  const handleAdd = (parentId?: number) => {
    setEditingRecord(null)
    form.resetFields()
    if (parentId) {
      form.setFieldsValue({ parentId })
    }
    setIsModalOpen(true)
  }

  const handleEdit = (record: Category) => {
    setEditingRecord(record)
    form.setFieldsValue(record)
    setIsModalOpen(true)
  }

  const handleDelete = (key: number) => {
    setData(data.filter((item) => item.key !== key))
    message.success("删除成功")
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
        const newCategory: Category = {
          key: Date.now(),
          id: Date.now(),
          ...values,
          contentCount: 0,
          status: "active",
          createdAt: new Date().toISOString(),
        }
        setData([newCategory, ...data])
        message.success("创建成功")
      }
      setIsModalOpen(false)
    })
  }

  const columns: ColumnsType<Category> = [
    {
      title: "分类名称",
      dataIndex: "name",
      key: "name",
      render: (text, record) => (
        <Space>
          {record.parentId ? (
            <FolderOutlined style={{ color: "#1890ff" }} />
          ) : (
            <FolderOpenOutlined style={{ color: "#722ed1" }} />
          )}
          <Text strong>{text}</Text>
        </Space>
      ),
    },
    {
      title: "Slug",
      dataIndex: "slug",
      key: "slug",
      render: (text) => <Text code>{text}</Text>,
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
      title: "状态",
      dataIndex: "status",
      key: "status",
      width: 80,
      render: (status) => (
        <Tag color={status === "active" ? "success" : "default"}>
          {status === "active" ? "启用" : "禁用"}
        </Tag>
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
      width: 150,
      render: (_, record) => (
        <Space size="small">
          <Tooltip title="添加子分类">
            <Button
              type="text"
              icon={<PlusOutlined />}
              size="small"
              onClick={() => handleAdd(record.id)}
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
          分类管理
        </Title>
        <Button type="primary" icon={<PlusOutlined />} onClick={() => handleAdd()}>
          新建分类
        </Button>
      </div>

      <Row gutter={24}>
        <Col span={16}>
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
        </Col>
        <Col span={8}>
          <Card title="分类树">
            <Tree
              showLine
              defaultExpandAll
              treeData={data
                .filter((item) => !item.parentId)
                .map((parent) => ({
                  title: parent.name,
                  key: parent.key,
                  icon: <FolderOpenOutlined />,
                  children: data
                    .filter((child) => child.parentId === parent.id)
                    .map((child) => ({
                      title: child.name,
                      key: child.key,
                      icon: <FolderOutlined />,
                    })),
                }))}
            />
          </Card>
        </Col>
      </Row>

      <Modal
        title={editingRecord ? "编辑分类" : "新建分类"}
        open={isModalOpen}
        onOk={handleModalOk}
        onCancel={() => setIsModalOpen(false)}
      >
        <Form form={form} layout="vertical">
          <Form.Item
            name="name"
            label="分类名称"
            rules={[{ required: true, message: "请输入分类名称" }]}
          >
            <Input placeholder="请输入分类名称" />
          </Form.Item>
          <Form.Item
            name="slug"
            label="Slug"
            rules={[{ required: true, message: "请输入 Slug" }]}
          >
            <Input placeholder="请输入 Slug" />
          </Form.Item>
          <Form.Item name="description" label="描述">
            <Input.TextArea placeholder="请输入描述" rows={3} />
          </Form.Item>
          <Form.Item name="parentId" label="父分类">
            <Input placeholder="留空表示顶级分类" />
          </Form.Item>
        </Form>
      </Modal>
    </div>
  )
}

export default CategoriesPage