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
  Tree,
  Row,
  Col,
} from "antd"
import {
  PlusOutlined,
  EditOutlined,
  DeleteOutlined,
  KeyOutlined,
  FolderOutlined,
  FileOutlined,
} from "@ant-design/icons"
import type { ColumnsType } from "antd/es/table"

const { Title, Text } = Typography

interface Permission {
  key: number
  id: number
  name: string
  code: string
  type: string
  parentId: number | null
  description: string
  status: string
  createdAt: string
}

const mockPermissions: Permission[] = [
  {
    key: 1,
    id: 1,
    name: "内容管理",
    code: "content",
    type: "module",
    parentId: null,
    description: "内容管理模块",
    status: "active",
    createdAt: "2026-01-01 00:00:00",
  },
  {
    key: 2,
    id: 2,
    name: "查看内容",
    code: "content:view",
    type: "action",
    parentId: 1,
    description: "查看内容列表和详情",
    status: "active",
    createdAt: "2026-01-01 00:00:00",
  },
  {
    key: 3,
    id: 3,
    name: "创建内容",
    code: "content:create",
    type: "action",
    parentId: 1,
    description: "创建新内容",
    status: "active",
    createdAt: "2026-01-01 00:00:00",
  },
  {
    key: 4,
    id: 4,
    name: "编辑内容",
    code: "content:edit",
    type: "action",
    parentId: 1,
    description: "编辑现有内容",
    status: "active",
    createdAt: "2026-01-01 00:00:00",
  },
  {
    key: 5,
    id: 5,
    name: "删除内容",
    code: "content:delete",
    type: "action",
    parentId: 1,
    description: "删除内容",
    status: "active",
    createdAt: "2026-01-01 00:00:00",
  },
  {
    key: 6,
    id: 6,
    name: "用户管理",
    code: "users",
    type: "module",
    parentId: null,
    description: "用户管理模块",
    status: "active",
    createdAt: "2026-01-01 00:00:00",
  },
  {
    key: 7,
    id: 7,
    name: "查看用户",
    code: "users:view",
    type: "action",
    parentId: 6,
    description: "查看用户列表和详情",
    status: "active",
    createdAt: "2026-01-01 00:00:00",
  },
  {
    key: 8,
    id: 8,
    name: "创建用户",
    code: "users:create",
    type: "action",
    parentId: 6,
    description: "创建新用户",
    status: "active",
    createdAt: "2026-01-01 00:00:00",
  },
  {
    key: 9,
    id: 9,
    name: "系统设置",
    code: "settings",
    type: "module",
    parentId: null,
    description: "系统设置模块",
    status: "active",
    createdAt: "2026-01-01 00:00:00",
  },
  {
    key: 10,
    id: 10,
    name: "查看设置",
    code: "settings:view",
    type: "action",
    parentId: 9,
    description: "查看系统设置",
    status: "active",
    createdAt: "2026-01-01 00:00:00",
  },
]

export function PermissionsPage() {
  const [data, setData] = useState<Permission[]>(mockPermissions)
  const [isModalOpen, setIsModalOpen] = useState(false)
  const [editingRecord, setEditingRecord] = useState<Permission | null>(null)
  const [form] = Form.useForm()

  const handleAdd = (parentId?: number) => {
    setEditingRecord(null)
    form.resetFields()
    if (parentId) {
      form.setFieldsValue({ parentId })
    }
    setIsModalOpen(true)
  }

  const handleEdit = (record: Permission) => {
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
        const newPermission: Permission = {
          key: Date.now(),
          id: Date.now(),
          ...values,
          status: "active",
          createdAt: new Date().toISOString(),
        }
        setData([newPermission, ...data])
        message.success("创建成功")
      }
      setIsModalOpen(false)
    })
  }

  const columns: ColumnsType<Permission> = [
    {
      title: "权限名称",
      dataIndex: "name",
      key: "name",
      render: (text, record) => (
        <Space>
          {record.type === "module" ? (
            <FolderOutlined style={{ color: "#1890ff" }} />
          ) : (
            <FileOutlined style={{ color: "#52c41a" }} />
          )}
          <Text strong>{text}</Text>
        </Space>
      ),
    },
    {
      title: "权限编码",
      dataIndex: "code",
      key: "code",
      render: (text) => <Text code>{text}</Text>,
    },
    {
      title: "类型",
      dataIndex: "type",
      key: "type",
      width: 100,
      render: (type) => (
        <Tag color={type === "module" ? "blue" : "green"}>
          {type === "module" ? "模块" : "操作"}
        </Tag>
      ),
    },
    {
      title: "描述",
      dataIndex: "description",
      key: "description",
      ellipsis: true,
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
          {record.type === "module" && (
            <Tooltip title="添加操作权限">
              <Button
                type="text"
                icon={<PlusOutlined />}
                size="small"
                onClick={() => handleAdd(record.id)}
              />
            </Tooltip>
          )}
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

  const treeData = data
    .filter((item) => !item.parentId)
    .map((parent) => ({
      title: parent.name,
      key: parent.key,
      icon: <FolderOutlined />,
      children: data
        .filter((child) => child.parentId === parent.id)
        .map((child) => ({
          title: child.name,
          key: child.key,
          icon: <FileOutlined />,
        })),
    }))

  return (
    <div>
      <div style={{ marginBottom: 24, display: "flex", justifyContent: "space-between" }}>
        <Title level={4} style={{ margin: 0 }}>
          权限管理
        </Title>
        <Button type="primary" icon={<PlusOutlined />} onClick={() => handleAdd()}>
          新建权限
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
          <Card title="权限树">
            <Tree
              showLine
              defaultExpandAll
              treeData={treeData}
            />
          </Card>
        </Col>
      </Row>

      <Modal
        title={editingRecord ? "编辑权限" : "新建权限"}
        open={isModalOpen}
        onOk={handleModalOk}
        onCancel={() => setIsModalOpen(false)}
      >
        <Form form={form} layout="vertical">
          <Form.Item
            name="name"
            label="权限名称"
            rules={[{ required: true, message: "请输入权限名称" }]}
          >
            <Input placeholder="请输入权限名称" />
          </Form.Item>
          <Form.Item
            name="code"
            label="权限编码"
            rules={[{ required: true, message: "请输入权限编码" }]}
          >
            <Input placeholder="请输入权限编码" />
          </Form.Item>
          <Form.Item
            name="type"
            label="类型"
            rules={[{ required: true, message: "请选择类型" }]}
          >
            <Input placeholder="请输入类型" />
          </Form.Item>
          <Form.Item name="description" label="描述">
            <Input.TextArea placeholder="请输入描述" rows={3} />
          </Form.Item>
        </Form>
      </Modal>
    </div>
  )
}

export default PermissionsPage