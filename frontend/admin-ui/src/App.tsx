import { BrowserRouter as Router, Routes, Route, Navigate } from "react-router-dom"
import { QueryClient, QueryClientProvider } from "@tanstack/react-query"
import { ConfigProvider, theme } from "antd"
import zhCN from "antd/locale/zh_CN"
import { AdminLayout } from "./layouts/AdminLayout"
import DashboardPage from "./pages/DashboardPage"
import ContentListPage from "./pages/content/ContentListPage"
import CategoriesPage from "./pages/content/CategoriesPage"
import TagsPage from "./pages/content/TagsPage"
import DocumentsPage from "./pages/content/DocumentsPage"
import UserListPage from "./pages/users/UserListPage"
import RolesPage from "./pages/users/RolesPage"
import PermissionsPage from "./pages/users/PermissionsPage"
import SearchAnalyticsPage from "./pages/search/SearchAnalyticsPage"
import KeywordsPage from "./pages/search/KeywordsPage"
import IndexesPage from "./pages/search/IndexesPage"
import CrawlerTasksPage from "./pages/crawler/CrawlerTasksPage"
import CrawlerPagesPage from "./pages/crawler/CrawlerPagesPage"
import CrawlerRulesPage from "./pages/crawler/CrawlerRulesPage"
import AnalyticsSearchPage from "./pages/analytics/AnalyticsSearchPage"
import AnalyticsUsersPage from "./pages/analytics/AnalyticsUsersPage"
import AnalyticsContentPage from "./pages/analytics/AnalyticsContentPage"
import VectorSearchPage from "./pages/ai/VectorSearchPage"
import RAGPage from "./pages/ai/RAGPage"
import ModelsPage from "./pages/ai/ModelsPage"
import BasicSettingsPage from "./pages/settings/BasicSettingsPage"
import NotificationSettingsPage from "./pages/settings/NotificationSettingsPage"
import SecuritySettingsPage from "./pages/settings/SecuritySettingsPage"

const queryClient = new QueryClient({
  defaultOptions: {
    queries: {
      staleTime: 5 * 60 * 1000, // 5 minutes
      retry: 1,
    },
  },
})

function App() {
  return (
    <QueryClientProvider client={queryClient}>
      <ConfigProvider
        locale={zhCN}
        theme={{
          algorithm: theme.darkAlgorithm,
          token: {
            colorPrimary: "#1890ff",
            borderRadius: 8,
            colorBgContainer: "#141414",
            colorBgElevated: "#1f1f1f",
          },
        }}
      >
        <Router>
          <Routes>
            <Route path="/" element={<AdminLayout />}>
              <Route index element={<Navigate to="/dashboard" replace />} />
              <Route path="dashboard" element={<DashboardPage />} />
              
              {/* Content Management */}
              <Route path="content">
                <Route path="articles" element={<ContentListPage />} />
                <Route path="categories" element={<CategoriesPage />} />
                <Route path="tags" element={<TagsPage />} />
                <Route path="documents" element={<DocumentsPage />} />
              </Route>
              
              {/* User Management */}
              <Route path="users">
                <Route path="list" element={<UserListPage />} />
                <Route path="roles" element={<RolesPage />} />
                <Route path="permissions" element={<PermissionsPage />} />
              </Route>
              
              {/* Search Management */}
              <Route path="search">
                <Route path="analytics" element={<SearchAnalyticsPage />} />
                <Route path="keywords" element={<KeywordsPage />} />
                <Route path="indexes" element={<IndexesPage />} />
              </Route>
              
              {/* Crawler Management */}
              <Route path="crawler">
                <Route path="tasks" element={<CrawlerTasksPage />} />
                <Route path="pages" element={<CrawlerPagesPage />} />
                <Route path="rules" element={<CrawlerRulesPage />} />
              </Route>
              
              {/* Analytics */}
              <Route path="analytics">
                <Route path="search" element={<AnalyticsSearchPage />} />
                <Route path="users" element={<AnalyticsUsersPage />} />
                <Route path="content" element={<AnalyticsContentPage />} />
              </Route>
              
              {/* AI Features */}
              <Route path="ai">
                <Route path="vector" element={<VectorSearchPage />} />
                <Route path="rag" element={<RAGPage />} />
                <Route path="models" element={<ModelsPage />} />
              </Route>
              
              {/* Settings */}
              <Route path="settings">
                <Route path="basic" element={<BasicSettingsPage />} />
                <Route path="notifications" element={<NotificationSettingsPage />} />
                <Route path="security" element={<SecuritySettingsPage />} />
              </Route>
            </Route>
          </Routes>
        </Router>
      </ConfigProvider>
    </QueryClientProvider>
  )
}

export default App