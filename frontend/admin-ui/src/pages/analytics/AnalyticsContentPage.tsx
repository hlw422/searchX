import { Card, Typography, Row, Col, Statistic, Space } from "antd"
import { FileTextOutlined, ArrowUpOutlined } from "@ant-design/icons"

const { Title } = Typography

export function AnalyticsContentPage() {
  return (
    <div>
      <Title level={4}>内容分析</Title>
      <Row gutter={[16, 16]}>
        <Col xs={24} sm={12} lg={6}>
          <Card><Statistic title="总内容数" value={128456} prefix={<FileTextOutlined />} /></Card>
        </Col>
        <Col xs={24} sm={12} lg={6}>
          <Card><Statistic title="今日新增" value={342} prefix={<ArrowUpOutlined style={{ color: "#52c41a" }} />} /></Card>
        </Col>
        <Col xs={24} sm={12} lg={6}>
          <Card><Statistic title="总浏览量" value={1567890} /></Card>
        </Col>
        <Col xs={24} sm={12} lg={6}>
          <Card><Statistic title="平均停留时间" value={3.5} suffix="分钟" /></Card>
        </Col>
      </Row>
      <Card style={{ marginTop: 16 }}>
        <Space direction="vertical" align="center" style={{ width: "100%", padding: "40px 0" }}>
          <FileTextOutlined style={{ fontSize: 48, color: "#1890ff" }} />
          <Typography.Text type="secondary">内容趋势图表区域（需集成 Recharts）</Typography.Text>
        </Space>
      </Card>
    </div>
  )
}

export default AnalyticsContentPage