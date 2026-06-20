import { Card, Typography, Form, Input, Select, Button, Space, Switch, Divider, message } from "antd"
import { SaveOutlined } from "@ant-design/icons"

const { Title, Text } = Typography

export function BasicSettingsPage() {
  const [form] = Form.useForm()

  const handleSave = () => {
    form.validateFields().then(() => {
      message.success("设置已保存")
    })
  }

  return (
    <div>
      <Title level={4}>基本设置</Title>
      <Card>
        <Form form={form} layout="vertical" initialValues={{ siteName: "SearchX", siteDescription: "企业级分布式全文检索与知识搜索平台", language: "zh-CN", timezone: "Asia/Shanghai", itemsPerPage: 10, enableRegistration: true, enableGuestAccess: false }}>
          <Title level={5}>站点信息</Title>
          <Form.Item name="siteName" label="站点名称" rules={[{ required: true }]}><Input /></Form.Item>
          <Form.Item name="siteDescription" label="站点描述"><Input.TextArea rows={3} /></Form.Item>
          <Form.Item name="siteUrl" label="站点URL"><Input placeholder="https://searchx.example.com" /></Form.Item>
          <Divider />
          <Title level={5}>区域设置</Title>
          <Form.Item name="language" label="默认语言"><Select options={[{ value: "zh-CN", label: "简体中文" }, { value: "en-US", label: "English" }]} /></Form.Item>
          <Form.Item name="timezone" label="时区"><Select options={[{ value: "Asia/Shanghai", label: "Asia/Shanghai (UTC+8)" }, { value: "America/New_York", label: "America/New_York (UTC-5)" }]} /></Form.Item>
          <Divider />
          <Title level={5}>功能开关</Title>
          <Form.Item name="enableRegistration" label="开放注册" valuePropName="checked"><Switch /></Form.Item>
          <Form.Item name="enableGuestAccess" label="访客访问" valuePropName="checked"><Switch /></Form.Item>
          <Form.Item name="itemsPerPage" label="每页显示条数"><Select options={[{ value: 10, label: "10" }, { value: 20, label: "20" }, { value: 50, label: "50" }]} /></Form.Item>
          <Form.Item>
            <Button type="primary" icon={<SaveOutlined />} onClick={handleSave}>保存设置</Button>
          </Form.Item>
        </Form>
      </Card>
    </div>
  )
}

export default BasicSettingsPage