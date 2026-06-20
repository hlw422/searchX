import { Card, Typography, Space, Statistic, Row, Col } from "antd"
import { BarChartOutlined, ArrowUpOutlined } from "@ant-design/icons"

const { Title } = Typography

export function AnalyticsSearchPage() {
  return (
    <div>
      <Title level={4}>搜索分析</Title>
      <Row gutter={[16, 16]}>
        <Col xs={24} sm={12} lg={6}>
          <Card>
            <Statistic title="今日搜索量" value={28456} prefix={<BarChartOutlined />} suffix={<ArrowUpOutlined style={{ color: "#52c41a" }} />} />
          </Card>
        </Col>
        <Col xs={24} sm={12} lg={6}>
          <Card>
            <Statistic title="独立用户" value={12845} prefix={<BarChartOutlined />} />
          </Card>
        </Col>
        <Col xs={24} sm={12} lg={6}>
          <Card>
            <Statistic title="平均响应时间" value={45} suffix="ms" />
          </Card>
        </Col>
        <Col xs={24} sm={12} lg={6}>
          <Card>
            <Statistic title="点击率" value={72.5} suffix="%" />
          </Card>
        </Col>
      </Row>
      <Card style={{ marginTop: 16 }}>
        <Space direction="vertical" align="center" style={{ width: "100%", padding: "40px 0" }}>
          <BarChartOutlined style={{ fontSize: 48, color: "#1890ff" }} />
          <Typography.Text type="secondary">搜索趋势图表区域（需集成 Recharts）</Typography.Text>
        </Space>
      </Card>
    </div>
  )
}

export default AnalyticsSearchPage