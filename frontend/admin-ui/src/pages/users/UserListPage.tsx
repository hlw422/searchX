import { useState } from "react"
import {
  Table,
  Card,
  Button,
  Space,
  Tag,
  Input,
  Select,
  Modal,
  Form,
  message,
  Popconfirm,
  Typography,
  Tooltip,
  Avatar,
  Row,
  Col,
  DatePicker,
} from "antd"
import {
  PlusOutlined,
  EditOutlined,
  DeleteOutlined,
  UserOutlined,
  SearchOutlined,
  FilterOutlined,
  ExportOutlined,
  MailOutlined,
  LockOutlined,
  UnlockOutlined,
} from "@ant-design/icons"
import type { ColumnsType } from "antd/es/table"

const { Title, Text } = Typography
const { RangePicker } = DatePicker

interface User {
  key: number
  id: number
  username: string
  email: string
  nickname: string
  avatar: string
  role: string
  status: string
  lastLogin: string
  createdAt: string
}

const mockUsers: User[] = [
  {
    key: 1,
    id: 1001,
    username: "admin",
    email: "admin@searchx.com",
    nickname: "超级管理员",
    avatar: "",
    role: "super_admin",
    status: "active",
    lastLogin: "2026-06-18 22:30:00",
    createdAt: "2026-01-01 00:00:00",
  },
  {
    key: 2,
    id: 1002,
    username: "editor01",
    email: "editor@searchx.com",
    nickname: "内容编辑",
    avatar: "",
    role: "editor",
    status: "active",
    lastLogin: "2026-06-18 20:15:00",
    createdAt: "2026-01-15 10:30:00",
  },
  {
    key: 3,
    id: 1003,
    username: "user001",
    email: "user001@example.com",
    nickname: "普通用户",
    avatar: "",
    role: "user",
    status: "active",
    lastLogin: "2026-06-18 18:45:00",
    createdAt: "2026-02-01 14:20:00",
  },
  {
    key: 4,
    id: 1004,
    username: "user002",
    email: "user002@example.com",
    nickname: "测试用户",
    avatar: "",
    role: "user",
    status: "inactive",
    lastLogin: "2026-06-10 09:30:00",
    createdAt: "2026-02-15 16:45:00",
  },
  {
    key: 5,
    id: 1005,
    username: "moderator",
    email: "mod@searchx.com",
    nickname: "内容审核员",
    avatar: "",
    role: "moderator",
    status: "active",
    lastLogin: "2026-06-18 21:00:00",
    createdAt: "2026-03-01 11:15:00",
  },
]

export function UserListPage() {
  const [data, setData] = useState<User[]>(mockUsers)
  const [selectedRowKeys, setSelectedRowKeys] = useState<number[]>([])
  const [searchText, setSearchText] = useState("")
  const [filterRole, setFilterRole] = useState<string>("all")
  const [filterStatus, setFilterStatus] = useState<string>("all")
  const [isModalOpen, setIsModalOpen] = useState(false)
  const [editingRecord, setEditingRecord] = useState<User | null>(null)
  const [form] = Form.useForm()

  const handleSearch = (value: string) => {
    setSearchText(value)
    const filtered = mockUsers.filter(
      (item) =>
        item.username.toLowerCase().includes(value.toLowerCase()) ||
        item.email.toLowerCase().includes(value.toLowerCase()) ||
        item.nickname.toLowerCase().includes(value.toLowerCase())
    )
    setData(filtered)
  }

  const handleFilter = () => {
    let filtered = mockUsers
    if (filterRole !== "all") {
      filtered = filtered.filter((item) => item.role === filterRole)
    }
    if (filterStatus !== "all") {
      filtered = filtered.filter((item) => item.status === filterStatus)
    }
    if (searchText) {
      filtered = filtered.filter(
        (item) =>
          item.username.toLowerCase().includes(searchText.toLowerCase()) ||
          item.email.toLowerCase().includes(searchText.toLowerCase()) ||
          item.nickname.toLowerCase().includes(searchText.toLowerCase())
      )
    }
    setData(filtered)
  }

  const handleAdd = () => {
    setEditingRecord(null)
    form.resetFields()
    setIsModalOpen(true)
  }

  const handleEdit = (record: User) => {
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
    message.success(`成功删除 ${selectedRowKeys.length} 个用户`)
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
        const newUser: User = {
          key: Date.now(),
          id: Date.now(),
          ...values,
          avatar: "",
          lastLogin: "-",
          createdAt: new Date().toISOString(),
        }
        setData([newUser, ...data])
        message.success("创建成功")
      }
      setIsModalOpen(false)
    })
  }

  const columns: ColumnsType<User> = [
    {
      title: "用户",
      key: "user",
      render: (_, record) => (
        <Space>
          <Avatar
            src={record.avatar}
            icon={<UserOutlined />}
            style={{
              background: "linear-gradient(135deg, #1890ff 0%, #722ed1 100%)",
            }}
          />
          <div>
            <div>
              <Text strong>{record.nickname}</Text>
            </div>
            <div>
              <Text type="secondary" style={{ fontSize: 12 }}>
                @{record.username}
              </Text>
            </div>
          </div>
        </Space>
      ),
    },
    {
      title: "邮箱",
      dataIndex: "email",
      key: "email",
      render: (text) => (
        <Space>
          <MailOutlined />
          <Text>{text}</Text>
        </Space>
      ),
    },
    {
      title: "角色",
      dataIndex: "role",
      key: "role",
      width: 120,
      render: (role) => {
        const roleMap: Record<string, { color: string; text: string }> = {
          super_admin: { color: "red", text: "超级管理员" },
          admin: { color: "orange", text: "管理员" },
          editor: { color: "blue", text: "编辑" },
          moderator: { color: "green", text: "审核员" },
          user: { color: "default", text: "普通用户" },
        }
        const { color, text } = roleMap[role] || { color: "default", text: role }
        return <Tag color={color}>{text}</Tag>
      },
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
      title: "最后登录",
      dataIndex: "lastLogin",
      key: "lastLogin",
      width: 160,
    },
    {
      title: "注册时间",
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
          <Tooltip title="编辑">
            <Button
              type="text"
              icon={<EditOutlined />}
              size="small"
              onClick={() => handleEdit(record)}
            />
          </Tooltip>
          <Tooltip title={record.status === "active" ? "禁用" : "启用"}>
            <Button
              type="text"
              icon={record.status === "active" ? <LockOutlined /> : <UnlockOutlined />}
              size="small"
              onClick={() => handleToggleStatus(record.key)}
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
          用户管理
        </Title>
        <Space>
          <Button icon={<ExportOutlined />}>导出</Button>
          <Button type="primary" icon={<PlusOutlined />} onClick={handleAdd}>
            新建用户
          </Button>
        </Space>
      </div>

      <Card>
        <Row gutter={[16, 16]} style={{ marginBottom: 16 }}>
          <Col flex="auto">
            <Space>
              <Input
                placeholder="搜索用户名、邮箱或昵称"
                prefix={<SearchOutlined />}
                value={searchText}
                onChange={(e) => handleSearch(e.target.value)}
                style={{ width: 250 }}
              />
              <Select
                value={filterRole}
                onChange={(value) => {
                  setFilterRole(value)
                  handleFilter()
                }}
                style={{ width: 120 }}
                options={[
                  { value: "all", label: "所有角色" },
                  { value: "super_admin", label: "超级管理员" },
                  { value: "admin", label: "管理员" },
                  { value: "editor", label: "编辑" },
                  { value: "moderator", label: "审核员" },
                  { value: "user", label: "普通用户" },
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
                  { value: "active", label: "活跃" },
                  { value: "inactive", label: "禁用" },
                ]}
              />
              <RangePicker style={{ width: 250 }} />
            </Space>
          </Col>
          <Col>
            <Space>
              {selectedRowKeys.length > 0 && (
                <Popconfirm
                  title={`确定要删除选中的 ${selectedRowKeys.length} 个用户吗？`}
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
        title={editingRecord ? "编辑用户" : "新建用户"}
        open={isModalOpen}
        onOk={handleModalOk}
        onCancel={() => setIsModalOpen(false)}
        width={640}
      >
        <Form form={form} layout="vertical">
          <Row gutter={16}>
            <Col span={12}>
              <Form.Item
                name="username"
                label="用户名"
                rules={[{ required: true, message: "请输入用户名" }]}
              >
                <Input placeholder="请输入用户名" />
              </Form.Item>
            </Col>
            <Col span={12}>
              <Form.Item
                name="nickname"
                label="昵称"
                rules={[{ required: true, message: "请输入昵称" }]}
              >
                <Input placeholder="请输入昵称" />
              </Form.Item>
            </Col>
          </Row>
          <Form.Item
            name="email"
            label="邮箱"
            rules={[
              { required: true, message: "请输入邮箱" },
              { type: "email", message: "请输入有效的邮箱地址" },
            ]}
          >
            <Input placeholder="请输入邮箱" />
          </Form.Item>
          {!editingRecord && (
            <Form.Item
              name="password"
              label="密码"
              rules={[{ required: true, message: "请输入密码" }]}
            >
              <Input.Password placeholder="请输入密码" />
            </Form.Item>
          )}
          <Row gutter={16}>
            <Col span={12}>
              <Form.Item
                name="role"
                label="角色"
                rules={[{ required: true, message: "请选择角色" }]}
              >
                <Select
                  placeholder="请选择角色"
                  options={[
                    { value: "super_admin", label: "超级管理员" },
                    { value: "admin", label: "管理员" },
                    { value: "editor", label: "编辑" },
                    { value: "moderator", label: "审核员" },
                    { value: "user", label: "普通用户" },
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
                    { value: "active", label: "活跃" },
                    { value: "inactive", label: "禁用" },
                  ]}
                />
              </Form.Item>
            </Col>
          </Row>
        </Form>
      </Modal>
    </div>
  )
}

export default UserListPage