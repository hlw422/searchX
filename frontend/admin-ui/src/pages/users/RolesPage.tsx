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
  Transfer,
  Tree,
} from "antd"
import {
  PlusOutlined,
  EditOutlined,
  DeleteOutlined,
  SafetyCertificateOutlined,
  SettingOutlined,
} from "@ant-design/icons"
import type { ColumnsType } from "antd/es/table"

const { Title, Text } = Typography

interface Role {
  key: number
  id: number
  name: string
  code: string
  description: string
  userCount: number
  status: string
  createdAt: string
}

const mockRoles: Role[] = [
  {
    key: 1,
    id: 1,
    name: "超级管理员",
    code: "super_admin",
    description: "拥有系统所有权限",
    userCount: 2,
    status: "active",
    createdAt: "2026-01-01 00:00:00",
  },
  {
    key: 2,
    id: 2,
    name: "管理员",
    code: "admin",
    description: "管理用户和内容",
    userCount: 5,
    status: "active",
    createdAt: "2026-01-01 00:00:00",
  },
  {
    key: 3,
    id: 3,
    name: "编辑",
    code: "editor",
    description: "创建和编辑内容",
    userCount: 12,
    status: "active",
    createdAt: "2026-01-01 00:00:00",
  },
  {
    key: 4,
    id: 4,
    name: "审核员",
    code: "moderator",
    description: "审核用户提交的内容",
    userCount: 8,
    status: "active",
    createdAt: "2026-01-01 00:00:00",
  },
  {
    key: 5,
    id: 5,
    name: "普通用户",
    code: "user",
    description: "基础用户权限",
    userCount: 156,
    status: "active",
    createdAt: "2026-01-01 00:00:00",
  },
]

const permissionTree = [
  {
    title: "内容管理",
    key: "content",
    children: [
      { title: "查看内容", key: "content:view" },
      { title: "创建内容", key: "content:create" },
      { title: "编辑内容", key: "content:edit" },
      { title: "删除内容", key: "content:delete" },
      { title: "发布内容", key: "content:publish" },
    ],
  },
  {
    title: "用户管理",
    key: "users",
    children: [
      { title: "查看用户", key: "users:view" },
      { title: "创建用户", key: "users:create" },
      { title: "编辑用户", key: "users:edit" },
      { title: "删除用户", key: "users:delete" },
      { title: "分配角色", key: "users:assign_role" },
    ],
  },
  {
    title: "系统设置",
    key: "settings",
    children: [
      { title: "查看设置", key: "settings:view" },
      { title: "修改设置", key: "settings:edit" },
      { title: "系统备份", key: "settings:backup" },
    ],
  },
  {
    title: "数据分析",
    key: "analytics",
    children: [
      { title: "查看分析", key: "analytics:view" },
      { title: "导出报表", key: "analytics:export" },
    ],
  },
]

export function RolesPage() {
  const [data, setData] = useState<Role[]>(mockRoles)
  const [isModalOpen, setIsModalOpen] = useState(false)
  const [isPermissionModalOpen, setIsPermissionModalOpen] = useState(false)
  const [editingRecord, setEditingRecord] = useState<Role | null>(null)
  const [form] = Form.useForm()
  const [checkedKeys, setCheckedKeys] = useState<string[]>([])

  const handleAdd = () => {
    setEditingRecord(null)
    form.resetFields()
    setIsModalOpen(true)
  }

  const handleEdit = (record: Role) => {
    setEditingRecord(record)
    form.setFieldsValue(record)
    setIsModalOpen(true)
  }

  const handleDelete = (key: number) => {
    setData(data.filter((item) => item.key !== key))
    message.success("删除成功")
  }

  const handlePermission = (record: Role) => {
    setEditingRecord(record)
    setCheckedKeys(["content:view", "content:create", "content:edit"])
    setIsPermissionModalOpen(true)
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
        const newRole: Role = {
          key: Date.now(),
          id: Date.now(),
          ...values,
          userCount: 0,
          status: "active",
          createdAt: new Date().toISOString(),
        }
        setData([newRole, ...data])
        message.success("创建成功")
      }
      setIsModalOpen(false)
    })
  }

  const handlePermissionOk = () => {
    message.success("权限更新成功")
    setIsPermissionModalOpen(false)
  }

  const columns: ColumnsType<Role> = [
    {
      title: "角色名称",
      dataIndex: "name",
      key: "name",
      render: (text, record) => (
        <Space>
          <SafetyCertificateOutlined style={{ color: "#1890ff" }} />
          <Text strong>{text}</Text>
        </Space>
      ),
    },
    {
      title: "角色编码",
      dataIndex: "code",
      key: "code",
      render: (text) => <Text code>{text}</Text>,
    },
    {
      title: "描述",
      dataIndex: "description",
      key: "description",
      ellipsis: true,
    },
    {
      title: "用户数量",
      dataIndex: "userCount",
      key: "userCount",
      width: 100,
      sorter: (a, b) => a.userCount - b.userCount,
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
      width: 180,
      render: (_, record) => (
        <Space size="small">
          <Tooltip title="权限配置">
            <Button
              type="text"
              icon={<SettingOutlined />}
              size="small"
              onClick={() => handlePermission(record)}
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
          角色管理
        </Title>
        <Button type="primary" icon={<PlusOutlined />} onClick={handleAdd}>
          新建角色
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
        title={editingRecord ? "编辑角色" : "新建角色"}
        open={isModalOpen}
        onOk={handleModalOk}
        onCancel={() => setIsModalOpen(false)}
      >
        <Form form={form} layout="vertical">
          <Form.Item
            name="name"
            label="角色名称"
            rules={[{ required: true, message: "请输入角色名称" }]}
          >
            <Input placeholder="请输入角色名称" />
          </Form.Item>
          <Form.Item
            name="code"
            label="角色编码"
            rules={[{ required: true, message: "请输入角色编码" }]}
          >
            <Input placeholder="请输入角色编码" />
          </Form.Item>
          <Form.Item name="description" label="描述">
            <Input.TextArea placeholder="请输入描述" rows={3} />
          </Form.Item>
        </Form>
      </Modal>

      <Modal
        title={`权限配置 - ${editingRecord?.name || ""}`}
        open={isPermissionModalOpen}
        onOk={handlePermissionOk}
        onCancel={() => setIsPermissionModalOpen(false)}
        width={600}
      >
        <Tree
          checkable
          defaultExpandAll
          checkedKeys={checkedKeys}
          onCheck={(keys) => setCheckedKeys(keys as string[])}
          treeData={permissionTree}
        />
      </Modal>
    </div>
  )
}

export default RolesPage