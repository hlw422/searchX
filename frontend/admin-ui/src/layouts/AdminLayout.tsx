import { useState } from "react"
import { Outlet, useNavigate, useLocation } from "react-router-dom"
import {
  Layout,
  Menu,
  Avatar,
  Dropdown,
  Space,
  Badge,
  theme,
} from "antd"
import {
  DashboardOutlined,
  FileTextOutlined,
  UserOutlined,
  SearchOutlined,
  RobotOutlined,
  BarChartOutlined,
  SettingOutlined,
  BellOutlined,
  MenuFoldOutlined,
  MenuUnfoldOutlined,
  LogoutOutlined,
  ProfileOutlined,
  SafetyCertificateOutlined,
} from "@ant-design/icons"
import type { MenuProps } from "antd"

const { Header, Sider, Content } = Layout

type MenuItem = Required<MenuProps>["items"][number]

function getItem(
  label: React.ReactNode,
  key: React.Key,
  icon?: React.ReactNode,
  children?: MenuItem[]
): MenuItem {
  return { key, icon, children, label } as MenuItem
}

const menuItems: MenuItem[] = [
  getItem("仪表板", "/dashboard", <DashboardOutlined />),
  getItem("内容管理", "/content", <FileTextOutlined />, [
    getItem("文章列表", "/content/articles"),
    getItem("分类管理", "/content/categories"),
    getItem("标签管理", "/content/tags"),
    getItem("文档管理", "/content/documents"),
  ]),
  getItem("用户管理", "/users", <UserOutlined />, [
    getItem("用户列表", "/users/list"),
    getItem("角色管理", "/users/roles"),
    getItem("权限管理", "/users/permissions"),
  ]),
  getItem("搜索管理", "/search", <SearchOutlined />, [
    getItem("搜索统计", "/search/analytics"),
    getItem("搜索词管理", "/search/keywords"),
    getItem("索引管理", "/search/indexes"),
  ]),
  getItem("爬虫管理", "/crawler", <RobotOutlined />, [
    getItem("任务列表", "/crawler/tasks"),
    getItem("抓取记录", "/crawler/pages"),
    getItem("规则配置", "/crawler/rules"),
  ]),
  getItem("数据分析", "/analytics", <BarChartOutlined />, [
    getItem("搜索分析", "/analytics/search"),
    getItem("用户分析", "/analytics/users"),
    getItem("内容分析", "/analytics/content"),
  ]),
  getItem("AI 功能", "/ai", <SafetyCertificateOutlined />, [
    getItem("向量搜索", "/ai/vector"),
    getItem("RAG 问答", "/ai/rag"),
    getItem("模型管理", "/ai/models"),
  ]),
  getItem("系统设置", "/settings", <SettingOutlined />, [
    getItem("基本设置", "/settings/basic"),
    getItem("通知设置", "/settings/notifications"),
    getItem("安全设置", "/settings/security"),
  ]),
]

export function AdminLayout() {
  const [collapsed, setCollapsed] = useState(false)
  const navigate = useNavigate()
  const location = useLocation()
  const {
    token: { colorBgContainer, borderRadiusLG },
  } = theme.useToken()

  const userMenuItems: MenuProps["items"] = [
    {
      key: "profile",
      icon: <ProfileOutlined />,
      label: "个人资料",
    },
    {
      key: "settings",
      icon: <SettingOutlined />,
      label: "账户设置",
    },
    {
      type: "divider",
    },
    {
      key: "logout",
      icon: <LogoutOutlined />,
      label: "退出登录",
      danger: true,
    },
  ]

  const handleMenuClick: MenuProps["onClick"] = ({ key }) => {
    navigate(key)
  }

  const handleUserMenuClick: MenuProps["onClick"] = ({ key }) => {
    switch (key) {
      case "profile":
        navigate("/profile")
        break
      case "settings":
        navigate("/settings/basic")
        break
      case "logout":
        // Handle logout
        navigate("/login")
        break
    }
  }

  return (
    <Layout style={{ minHeight: "100vh" }}>
      <Sider
        trigger={null}
        collapsible
        collapsed={collapsed}
        style={{
          overflow: "auto",
          height: "100vh",
          position: "fixed",
          left: 0,
          top: 0,
          bottom: 0,
          background: "linear-gradient(180deg, #001529 0%, #002140 100%)",
        }}
      >
        <div
          style={{
            height: 64,
            display: "flex",
            alignItems: "center",
            justifyContent: "center",
            borderBottom: "1px solid rgba(255, 255, 255, 0.1)",
          }}
        >
          <div
            style={{
              width: 40,
              height: 40,
              borderRadius: 8,
              background: "linear-gradient(135deg, #1890ff 0%, #722ed1 100%)",
              display: "flex",
              alignItems: "center",
              justifyContent: "center",
            }}
          >
            <SearchOutlined style={{ fontSize: 20, color: "#fff" }} />
          </div>
          {!collapsed && (
            <span
              style={{
                color: "#fff",
                fontSize: 18,
                fontWeight: 600,
                marginLeft: 12,
                background: "linear-gradient(90deg, #1890ff, #722ed1)",
                WebkitBackgroundClip: "text",
                WebkitTextFillColor: "transparent",
              }}
            >
              SearchX
            </span>
          )}
        </div>
        <Menu
          theme="dark"
          mode="inline"
          selectedKeys={[location.pathname]}
          defaultOpenKeys={["/content", "/users", "/search", "/crawler", "/analytics", "/ai", "/settings"]}
          items={menuItems}
          onClick={handleMenuClick}
          style={{
            background: "transparent",
            borderRight: "none",
          }}
        />
      </Sider>
      <Layout style={{ marginLeft: collapsed ? 80 : 256, transition: "all 0.2s" }}>
        <Header
          style={{
            padding: "0 24px",
            background: colorBgContainer,
            display: "flex",
            alignItems: "center",
            justifyContent: "space-between",
            boxShadow: "0 1px 4px rgba(0, 0, 0, 0.08)",
            position: "sticky",
            top: 0,
            zIndex: 10,
          }}
        >
          <Space>
            {collapsed ? (
              <MenuUnfoldOutlined
                style={{ fontSize: 18, cursor: "pointer" }}
                onClick={() => setCollapsed(false)}
              />
            ) : (
              <MenuFoldOutlined
                style={{ fontSize: 18, cursor: "pointer" }}
                onClick={() => setCollapsed(true)}
              />
            )}
          </Space>
          <Space size="middle">
            <Badge count={5} size="small">
              <BellOutlined
                style={{ fontSize: 18, cursor: "pointer" }}
              />
            </Badge>
            <Dropdown
              menu={{
                items: userMenuItems,
                onClick: handleUserMenuClick,
              }}
              placement="bottomRight"
            >
              <Space style={{ cursor: "pointer" }}>
                <Avatar
                  style={{
                    background: "linear-gradient(135deg, #1890ff 0%, #722ed1 100%)",
                  }}
                  icon={<UserOutlined />}
                />
                <span style={{ fontWeight: 500 }}>管理员</span>
              </Space>
            </Dropdown>
          </Space>
        </Header>
        <Content
          style={{
            margin: "24px",
            padding: 24,
            background: colorBgContainer,
            borderRadius: borderRadiusLG,
            minHeight: 280,
          }}
        >
          <Outlet />
        </Content>
      </Layout>
    </Layout>
  )
}