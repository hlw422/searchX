import { useState } from "react"
import { useNavigate } from "react-router-dom"
import { useTheme } from "@/components/theme-provider"
import {
  Settings,
  Sun,
  Moon,
  Monitor,
  Bell,
  Search,
  Globe,
  Shield,
  Palette,
  Keyboard,
  ChevronRight,
  Save,
  RotateCcw,
  Check,
} from "lucide-react"
import { cn } from "@/lib/utils"

interface SettingSection {
  id: string
  title: string
  description: string
  icon: React.ComponentType<{ className?: string }>
  content: React.ReactNode
}

export function SettingsPage() {
  const navigate = useNavigate()
  const { theme, setTheme } = useTheme()
  const [activeSection, setActiveSection] = useState("appearance")
  const [notifications, setNotifications] = useState({
    searchAlerts: true,
    contentUpdates: false,
    weeklyDigest: true,
    pushNotifications: false,
  })
  const [searchPreferences, setSearchPreferences] = useState({
    defaultSearchType: "fulltext",
    resultsPerPage: 10,
    safeSearch: true,
    autoComplete: true,
    searchHistory: true,
  })
  const [privacy, setPrivacy] = useState({
    shareSearchHistory: false,
    allowRecommendations: true,
    publicProfile: false,
    dataCollection: true,
  })

  const handleSaveSettings = () => {
    // In a real app, this would save to backend
    console.log("Settings saved:", {
      theme,
      notifications,
      searchPreferences,
      privacy,
    })
  }

  const handleResetSettings = () => {
    setTheme("system")
    setNotifications({
      searchAlerts: true,
      contentUpdates: false,
      weeklyDigest: true,
      pushNotifications: false,
    })
    setSearchPreferences({
      defaultSearchType: "fulltext",
      resultsPerPage: 10,
      safeSearch: true,
      autoComplete: true,
      searchHistory: true,
    })
    setPrivacy({
      shareSearchHistory: false,
      allowRecommendations: true,
      publicProfile: false,
      dataCollection: true,
    })
  }

  const sections: SettingSection[] = [
    {
      id: "appearance",
      title: "外观设置",
      description: "自定义界面主题和显示风格",
      icon: Palette,
      content: (
        <div className="space-y-6">
          <div>
            <h3 className="text-lg font-medium text-white mb-4">主题模式</h3>
            <div className="grid grid-cols-3 gap-4">
              {[
                { value: "light", label: "浅色", icon: Sun },
                { value: "dark", label: "深色", icon: Moon },
                { value: "system", label: "跟随系统", icon: Monitor },
              ].map(({ value, label, icon: Icon }) => (
                <button
                  key={value}
                  onClick={() => setTheme(value as "light" | "dark" | "system")}
                  className={cn(
                    "flex flex-col items-center p-4 rounded-xl border-2 transition-all duration-200",
                    theme === value
                      ? "border-blue-500 bg-blue-500/10 text-blue-400"
                      : "border-white/10 bg-white/5 text-gray-300 hover:border-white/20 hover:bg-white/10"
                  )}
                >
                  <Icon className="w-6 h-6 mb-2" />
                  <span className="text-sm font-medium">{label}</span>
                  {theme === value && (
                    <Check className="w-4 h-4 mt-2 text-blue-400" />
                  )}
                </button>
              ))}
            </div>
          </div>

          <div>
            <h3 className="text-lg font-medium text-white mb-4">界面语言</h3>
            <select className="w-full p-3 bg-white/5 border border-white/10 rounded-lg text-white focus:border-blue-500 focus:ring-1 focus:ring-blue-500">
              <option value="zh-CN">简体中文</option>
              <option value="en-US">English (US)</option>
              <option value="ja-JP">日本語</option>
              <option value="ko-KR">한국어</option>
            </select>
          </div>

          <div>
            <h3 className="text-lg font-medium text-white mb-4">字体大小</h3>
            <div className="flex items-center space-x-4">
              <span className="text-sm text-gray-400">小</span>
              <input
                type="range"
                min="12"
                max="20"
                defaultValue="16"
                className="flex-1 h-2 bg-white/10 rounded-lg appearance-none cursor-pointer"
              />
              <span className="text-sm text-gray-400">大</span>
            </div>
          </div>
        </div>
      ),
    },
    {
      id: "notifications",
      title: "通知设置",
      description: "管理您的通知偏好和提醒方式",
      icon: Bell,
      content: (
        <div className="space-y-6">
          <div className="space-y-4">
            {[
              {
                key: "searchAlerts",
                label: "搜索提醒",
                description: "当有新的搜索结果匹配您的兴趣时通知您",
              },
              {
                key: "contentUpdates",
                label: "内容更新",
                description: "订阅的内容有更新时发送通知",
              },
              {
                key: "weeklyDigest",
                label: "每周摘要",
                description: "每周发送热门内容和搜索趋势摘要",
              },
              {
                key: "pushNotifications",
                label: "推送通知",
                description: "启用浏览器推送通知",
              },
            ].map(({ key, label, description }) => (
              <div
                key={key}
                className="flex items-center justify-between p-4 bg-white/5 rounded-xl"
              >
                <div>
                  <p className="text-white font-medium">{label}</p>
                  <p className="text-sm text-gray-400 mt-1">{description}</p>
                </div>
                <button
                  onClick={() =>
                    setNotifications((prev) => ({
                      ...prev,
                      [key]: !prev[key as keyof typeof notifications],
                    }))
                  }
                  className={cn(
                    "relative inline-flex h-6 w-11 items-center rounded-full transition-colors",
                    notifications[key as keyof typeof notifications]
                      ? "bg-blue-500"
                      : "bg-white/20"
                  )}
                >
                  <span
                    className={cn(
                      "inline-block h-4 w-4 transform rounded-full bg-white transition-transform",
                      notifications[key as keyof typeof notifications]
                        ? "translate-x-6"
                        : "translate-x-1"
                    )}
                  />
                </button>
              </div>
            ))}
          </div>

          <div>
            <h3 className="text-lg font-medium text-white mb-4">通知时间</h3>
            <div className="grid grid-cols-2 gap-4">
              <div>
                <label className="block text-sm text-gray-400 mb-2">
                  开始时间
                </label>
                <input
                  type="time"
                  defaultValue="09:00"
                  className="w-full p-3 bg-white/5 border border-white/10 rounded-lg text-white focus:border-blue-500 focus:ring-1 focus:ring-blue-500"
                />
              </div>
              <div>
                <label className="block text-sm text-gray-400 mb-2">
                  结束时间
                </label>
                <input
                  type="time"
                  defaultValue="22:00"
                  className="w-full p-3 bg-white/5 border border-white/10 rounded-lg text-white focus:border-blue-500 focus:ring-1 focus:ring-blue-500"
                />
              </div>
            </div>
          </div>
        </div>
      ),
    },
    {
      id: "search",
      title: "搜索偏好",
      description: "自定义搜索行为和结果显示",
      icon: Search,
      content: (
        <div className="space-y-6">
          <div>
            <h3 className="text-lg font-medium text-white mb-4">
              默认搜索类型
            </h3>
            <div className="grid grid-cols-2 gap-4">
              {[
                { value: "fulltext", label: "全文搜索", description: "搜索所有文本内容" },
                { value: "vector", label: "语义搜索", description: "基于AI的语义理解搜索" },
                { value: "hybrid", label: "混合搜索", description: "结合全文和语义搜索" },
                { value: "exact", label: "精确搜索", description: "精确匹配关键词" },
              ].map(({ value, label, description }) => (
                <button
                  key={value}
                  onClick={() =>
                    setSearchPreferences((prev) => ({
                      ...prev,
                      defaultSearchType: value,
                    }))
                  }
                  className={cn(
                    "p-4 rounded-xl border-2 text-left transition-all duration-200",
                    searchPreferences.defaultSearchType === value
                      ? "border-blue-500 bg-blue-500/10"
                      : "border-white/10 bg-white/5 hover:border-white/20 hover:bg-white/10"
                  )}
                >
                  <p className="text-white font-medium">{label}</p>
                  <p className="text-sm text-gray-400 mt-1">{description}</p>
                </button>
              ))}
            </div>
          </div>

          <div>
            <h3 className="text-lg font-medium text-white mb-4">
              每页显示结果数
            </h3>
            <select
              value={searchPreferences.resultsPerPage}
              onChange={(e) =>
                setSearchPreferences((prev) => ({
                  ...prev,
                  resultsPerPage: parseInt(e.target.value),
                }))
              }
              className="w-full p-3 bg-white/5 border border-white/10 rounded-lg text-white focus:border-blue-500 focus:ring-1 focus:ring-blue-500"
            >
              <option value="5">5 条结果</option>
              <option value="10">10 条结果</option>
              <option value="20">20 条结果</option>
              <option value="50">50 条结果</option>
            </select>
          </div>

          <div className="space-y-4">
            {[
              {
                key: "safeSearch",
                label: "安全搜索",
                description: "过滤不适宜的搜索结果",
              },
              {
                key: "autoComplete",
                label: "自动补全",
                description: "在输入时显示搜索建议",
              },
              {
                key: "searchHistory",
                label: "保存搜索历史",
                description: "记录您的搜索历史以改进体验",
              },
            ].map(({ key, label, description }) => (
              <div
                key={key}
                className="flex items-center justify-between p-4 bg-white/5 rounded-xl"
              >
                <div>
                  <p className="text-white font-medium">{label}</p>
                  <p className="text-sm text-gray-400 mt-1">{description}</p>
                </div>
                <button
                  onClick={() =>
                    setSearchPreferences((prev) => ({
                      ...prev,
                      [key]: !prev[key as keyof typeof searchPreferences],
                    }))
                  }
                  className={cn(
                    "relative inline-flex h-6 w-11 items-center rounded-full transition-colors",
                    searchPreferences[key as keyof typeof searchPreferences]
                      ? "bg-blue-500"
                      : "bg-white/20"
                  )}
                >
                  <span
                    className={cn(
                      "inline-block h-4 w-4 transform rounded-full bg-white transition-transform",
                      searchPreferences[key as keyof typeof searchPreferences]
                        ? "translate-x-6"
                        : "translate-x-1"
                    )}
                  />
                </button>
              </div>
            ))}
          </div>
        </div>
      ),
    },
    {
      id: "privacy",
      title: "隐私与安全",
      description: "控制您的数据和隐私设置",
      icon: Shield,
      content: (
        <div className="space-y-6">
          <div className="space-y-4">
            {[
              {
                key: "shareSearchHistory",
                label: "共享搜索历史",
                description: "允许匿名共享搜索历史以改进搜索质量",
              },
              {
                key: "allowRecommendations",
                label: "个性化推荐",
                description: "基于您的活动提供个性化内容推荐",
              },
              {
                key: "publicProfile",
                label: "公开个人资料",
                description: "让其他用户可以看到您的个人资料",
              },
              {
                key: "dataCollection",
                label: "数据收集",
                description: "允许收集使用数据以改进服务",
              },
            ].map(({ key, label, description }) => (
              <div
                key={key}
                className="flex items-center justify-between p-4 bg-white/5 rounded-xl"
              >
                <div>
                  <p className="text-white font-medium">{label}</p>
                  <p className="text-sm text-gray-400 mt-1">{description}</p>
                </div>
                <button
                  onClick={() =>
                    setPrivacy((prev) => ({
                      ...prev,
                      [key]: !prev[key as keyof typeof privacy],
                    }))
                  }
                  className={cn(
                    "relative inline-flex h-6 w-11 items-center rounded-full transition-colors",
                    privacy[key as keyof typeof privacy]
                      ? "bg-blue-500"
                      : "bg-white/20"
                  )}
                >
                  <span
                    className={cn(
                      "inline-block h-4 w-4 transform rounded-full bg-white transition-transform",
                      privacy[key as keyof typeof privacy]
                        ? "translate-x-6"
                        : "translate-x-1"
                    )}
                  />
                </button>
              </div>
            ))}
          </div>

          <div>
            <h3 className="text-lg font-medium text-white mb-4">
              数据管理
            </h3>
            <div className="space-y-3">
              <button className="w-full p-4 bg-white/5 rounded-xl text-left hover:bg-white/10 transition-colors">
                <p className="text-white font-medium">导出我的数据</p>
                <p className="text-sm text-gray-400 mt-1">
                  下载您的所有搜索历史和收藏内容
                </p>
              </button>
              <button className="w-full p-4 bg-red-500/10 rounded-xl text-left hover:bg-red-500/20 transition-colors">
                <p className="text-red-400 font-medium">删除我的账户</p>
                <p className="text-sm text-gray-400 mt-1">
                  永久删除您的账户和所有相关数据
                </p>
              </button>
            </div>
          </div>
        </div>
      ),
    },
    {
      id: "keyboard",
      title: "快捷键",
      description: "查看和自定义键盘快捷键",
      icon: Keyboard,
      content: (
        <div className="space-y-6">
          <div className="space-y-4">
            {[
              { keys: ["⌘", "K"], action: "打开快速搜索" },
              { keys: ["⌘", "Enter"], action: "执行搜索" },
              { keys: ["⌘", "H"], action: "查看搜索历史" },
              { keys: ["⌘", "F"], action: "添加到收藏" },
              { keys: ["⌘", "D"], action: "切换深色模式" },
              { keys: ["⌘", ","], action: "打开设置" },
              { keys: ["Esc"], action: "关闭弹窗" },
              { keys: ["↑", "↓"], action: "浏览搜索建议" },
            ].map(({ keys, action }, index) => (
              <div
                key={index}
                className="flex items-center justify-between p-4 bg-white/5 rounded-xl"
              >
                <span className="text-white">{action}</span>
                <div className="flex items-center space-x-1">
                  {keys.map((key, i) => (
                    <kbd
                      key={i}
                      className="px-2 py-1 bg-white/10 rounded text-sm font-mono text-gray-300 border border-white/20"
                    >
                      {key}
                    </kbd>
                  ))}
                </div>
              </div>
            ))}
          </div>
        </div>
      ),
    },
  ]

  const activeContent = sections.find((s) => s.id === activeSection)?.content

  return (
    <div className="min-h-screen pt-20 pb-10">
      <div className="max-w-6xl mx-auto px-4 sm:px-6 lg:px-8">
        {/* Header */}
        <div className="mb-8">
          <div className="flex items-center space-x-3 mb-2">
            <Settings className="w-8 h-8 text-blue-400" />
            <h1 className="text-3xl font-bold text-white">设置</h1>
          </div>
          <p className="text-gray-400">管理您的账户设置和偏好</p>
        </div>

        <div className="flex flex-col lg:flex-row gap-8">
          {/* Sidebar Navigation */}
          <div className="lg:w-64 flex-shrink-0">
            <nav className="space-y-1">
              {sections.map((section) => {
                const Icon = section.icon
                return (
                  <button
                    key={section.id}
                    onClick={() => setActiveSection(section.id)}
                    className={cn(
                      "w-full flex items-center px-4 py-3 rounded-xl transition-all duration-200",
                      activeSection === section.id
                        ? "bg-blue-500/10 text-blue-400 border border-blue-500/20"
                        : "text-gray-300 hover:bg-white/5 hover:text-white"
                    )}
                  >
                    <Icon className="w-5 h-5 mr-3" />
                    <span className="font-medium">{section.title}</span>
                    <ChevronRight className="w-4 h-4 ml-auto" />
                  </button>
                )
              })}
            </nav>
          </div>

          {/* Main Content */}
          <div className="flex-1">
            <div className="glass rounded-2xl p-6 sm:p-8">
              <div className="mb-6">
                <h2 className="text-xl font-semibold text-white">
                  {sections.find((s) => s.id === activeSection)?.title}
                </h2>
                <p className="text-sm text-gray-400 mt-1">
                  {sections.find((s) => s.id === activeSection)?.description}
                </p>
              </div>

              {activeContent}

              {/* Action Buttons */}
              <div className="flex items-center justify-end space-x-4 mt-8 pt-6 border-t border-white/10">
                <button
                  onClick={handleResetSettings}
                  className="flex items-center px-4 py-2 text-gray-400 hover:text-white transition-colors"
                >
                  <RotateCcw className="w-4 h-4 mr-2" />
                  重置默认
                </button>
                <button
                  onClick={handleSaveSettings}
                  className="flex items-center px-6 py-2 bg-blue-500 hover:bg-blue-600 text-white rounded-lg transition-colors"
                >
                  <Save className="w-4 h-4 mr-2" />
                  保存设置
                </button>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>
  )
}