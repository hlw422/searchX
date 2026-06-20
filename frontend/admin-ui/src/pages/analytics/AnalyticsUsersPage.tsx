import { Card, Typography, Row, Col, Statistic, Space } from "antd"
import { UserOutlined, ArrowUpOutlined } from "@ant-design/icons"

const { Title } = Typography

export function AnalyticsUsersPage() {
  return (
    <div>
      <Title level={4}>用户分析</Title>
      <Row gutter={[16, 16]}>
        <Col xs={24} sm={12} lg={6}>
          <Card><Statistic title="总用户" value={52849} prefix={<UserOutlined />} /></Card>
        </Col>
        <Col xs={24} sm={12} lg={6}>
          <Card><Statistic title="今日新增" value={156} prefix={<ArrowUpOutlined style={{ color: "#52c41a" }} />} /></Card>
        </Col>
        <Col xs={24} sm={12} lg={6}>
          <Card><Statistic title="活跃用户" value={8920} /></Card>
        </Col>
        <Col xs={24} sm={12} lg={6}>
          <Card><Statistic title="留存率" value={78.5} suffix="%" /></Card>
        </Col>
      </Row>
      <Card style={{ marginTop: 16 }}>
        <Space direction="vertical" align="center" style={{ width: "100%", padding: "40px 0" }}>
          <UserOutlined style={{ fontSize: 48, color: "#1890ff" }} />
          <Typography.Text type="secondary">用户趋势图表区域（需集成 Recharts）</Typography.Text>
        </Space>
      </Card>
    </div>
  )
}

export default AnalyticsUsersPage