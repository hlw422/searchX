import { Card, Typography, Row, Col, Statistic, Space, Input, Button, List, Avatar } from "antd"
import { RobotOutlined, SendOutlined, UserOutlined } from "@ant-design/icons"
import { useState } from "react"

const { Title, Text, Paragraph } = Typography
const { TextArea } = Input

interface Message {
  role: "user" | "assistant"
  content: string
}

export function RAGPage() {
  const [messages, setMessages] = useState<Message[]>([
    { role: "assistant", content: "你好！我是 SearchX AI 助手，有什么可以帮您的？" },
  ])
  const [input, setInput] = useState("")
  const [loading, setLoading] = useState(false)

  const handleSend = () => {
    if (!input.trim()) return
    const userMsg: Message = { role: "user", content: input }
    setMessages((prev) => [...prev, userMsg])
    setInput("")
    setLoading(true)
    setTimeout(() => {
      setMessages((prev) => [
        ...prev,
        { role: "assistant", content: `根据知识库检索，关于"${input}"的信息如下：这是一个基于 RAG 的回答示例。在实际应用中，系统会从 Elasticsearch 中检索相关文档，然后使用 LLM 生成准确的回答。` },
      ])
      setLoading(false)
    }, 1000)
  }

  return (
    <div>
      <Title level={4}>RAG 问答</Title>
      <Row gutter={[16, 16]} style={{ marginBottom: 24 }}>
        <Col xs={24} sm={8}><Card><Statistic title="知识库文档" value={12580} /></Card></Col>
        <Col xs={24} sm={8}><Card><Statistic title="今日问答" value={1560} /></Card></Col>
        <Col xs={24} sm={8}><Card><Statistic title="平均准确率" value={92.5} suffix="%" /></Card></Col>
      </Row>
      <Card style={{ height: 500, display: "flex", flexDirection: "column" }}>
        <div style={{ flex: 1, overflow: "auto", marginBottom: 16 }}>
          <List
            dataSource={messages}
            renderItem={(msg) => (
              <List.Item style={{ border: "none", padding: "8px 0" }}>
                <List.Item.Meta
                  avatar={
                    <Avatar
                      icon={msg.role === "user" ? <UserOutlined /> : <RobotOutlined />}
                      style={{ background: msg.role === "user" ? "#1890ff" : "#722ed1" }}
                    />
                  }
                  title={<Text type="secondary">{msg.role === "user" ? "我" : "AI 助手"}</Text>}
                  description={<Paragraph style={{ marginBottom: 0 }}>{msg.content}</Paragraph>}
                />
              </List.Item>
            )}
          />
        </div>
        <Space.Compact style={{ width: "100%" }}>
          <TextArea
            value={input}
            onChange={(e) => setInput(e.target.value)}
            placeholder="输入问题..."
            autoSize={{ minRows: 1, maxRows: 3 }}
            onPressEnter={(e) => {
              if (!e.shiftKey) {
                e.preventDefault()
                handleSend()
              }
            }}
          />
          <Button type="primary" icon={<SendOutlined />} onClick={handleSend} loading={loading}>
            发送
          </Button>
        </Space.Compact>
      </Card>
    </div>
  )
}

export default RAGPage