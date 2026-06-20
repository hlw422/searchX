import { Card, Typography, Form, Switch, TimePicker, Button, Divider, Space, Select, message } from "antd"
import { SaveOutlined, BellOutlined } from "@ant-design/icons"

const { Title } = Typography

export function NotificationSettingsPage() {
  const [form] = Form.useForm()

  const handleSave = () => {
    message.success("通知设置已保存")
  }

  return (
    <div>
      <Title level={4}>通知设置</Title>
      <Card>
        <Form form={form} layout="vertical" initialValues={{ emailNotifications: true, searchAlerts: true, contentUpdates: true, weeklyDigest: true, systemAlerts: true, pushEnabled: false, digestFrequency: "weekly" }}>
          <Title level={5}>邮件通知</Title>
          <Form.Item name="emailNotifications" label="启用邮件通知" valuePropName="checked"><Switch /></Form.Item>
          <Form.Item name="searchAlerts" label="搜索提醒" valuePropName="checked"><Switch /></Form.Item>
          <Form.Item name="contentUpdates" label="内容更新通知" valuePropName="checked"><Switch /></Form.Item>
          <Form.Item name="weeklyDigest" label="每周摘要" valuePropName="checked"><Switch /></Form.Item>
          <Divider />
          <Title level={5}>系统通知</Title>
          <Form.Item name="systemAlerts" label="系统告警" valuePropName="checked"><Switch /></Form.Item>
          <Form.Item name="pushEnabled" label="浏览器推送" valuePropName="checked"><Switch /></Form.Item>
          <Form.Item name="digestFrequency" label="摘要频率"><Select options={[{ value: "daily", label: "每日" }, { value: "weekly", label: "每周" }, { value: "monthly", label: "每月" }]} /></Form.Item>
          <Form.Item>
            <Button type="primary" icon={<SaveOutlined />} onClick={handleSave}>保存设置</Button>
          </Form.Item>
        </Form>
      </Card>
    </div>
  )
}

export default NotificationSettingsPage