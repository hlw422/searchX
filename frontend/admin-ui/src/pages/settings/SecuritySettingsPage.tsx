import { Card, Typography, Form, Switch, InputNumber, Button, Divider, Space, Tag, Table, message, Popconfirm } from "antd"
import { SaveOutlined, SafetyOutlined, LockOutlined, DeleteOutlined } from "@ant-design/icons"
import type { ColumnsType } from "antd/es/table"

const { Title, Text } = Typography

interface Session {
  key: number
  device: string
  ip: string
  location: string
  lastActive: string
  current: boolean
}

const mockSessions: Session[] = [
  { key: 1, device: "Chrome / Windows", ip: "192.168.1.100", location: "上海", lastActive: "2026-06-18 22:30:00", current: true },
  { key: 2, device: "Safari / macOS", ip: "10.0.0.50", location: "北京", lastActive: "2026-06-18 20:15:00", current: false },
  { key: 3, device: "Firefox / Linux", ip: "172.16.0.25", location: "深圳", lastActive: "2026-06-17 15:00:00", current: false },
]

const columns: ColumnsType<Session> = [
  { title: "设备", dataIndex: "device", key: "device", render: (t, r) => <Space>{t}{r.current && <Tag color="blue">当前</Tag>}</Space> },
  { title: "IP 地址", dataIndex: "ip", key: "ip" },
  { title: "位置", dataIndex: "location", key: "location" },
  { title: "最后活跃", dataIndex: "lastActive", key: "lastActive" },
  {
    title: "操作", key: "action",
    render: (_, record) => !record.current && (
      <Popconfirm title="确定要终止此会话吗？" onConfirm={() => message.success("会话已终止")}>
        <Button type="text" danger size="small">终止</Button>
      </Popconfirm>
    ),
  },
]

export function SecuritySettingsPage() {
  const [form] = Form.useForm()

  return (
    <div>
      <Title level={4}>安全设置</Title>
      <Card style={{ marginBottom: 16 }}>
        <Form form={form} layout="vertical" initialValues={{ sessionTimeout: 30, maxLoginAttempts: 5, twoFactor: false, passwordMinLength: 8, apiRateLimit: 100 }}>
          <Title level={5}><SafetyOutlined /> 安全策略</Title>
          <Form.Item name="sessionTimeout" label="会话超时（分钟）"><InputNumber min={5} max={1440} /></Form.Item>
          <Form.Item name="maxLoginAttempts" label="最大登录尝试次数"><InputNumber min={3} max={10} /></Form.Item>
          <Form.Item name="twoFactor" label="双因素认证" valuePropName="checked"><Switch /></Form.Item>
          <Form.Item name="passwordMinLength" label="密码最小长度"><InputNumber min={6} max={32} /></Form.Item>
          <Form.Item name="apiRateLimit" label="API 速率限制（次/分钟）"><InputNumber min={10} max={10000} /></Form.Item>
          <Divider />
          <Title level={5}><LockOutlined /> 会话管理</Title>
          <Table columns={columns} dataSource={mockSessions} pagination={false} size="small" />
          <Divider />
          <Form.Item>
            <Space>
              <Button type="primary" icon={<SaveOutlined />} onClick={() => message.success("安全设置已保存")}>保存设置</Button>
              <Popconfirm title="确定要终止所有其他会话吗？" onConfirm={() => message.success("已终止所有其他会话")}>
                <Button danger icon={<DeleteOutlined />}>终止所有其他会话</Button>
              </Popconfirm>
            </Space>
          </Form.Item>
        </Form>
      </Card>
    </div>
  )
}

export default SecuritySettingsPage