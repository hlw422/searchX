import { useState } from "react"
import { useNavigate } from "react-router-dom"
import { useQuery } from "@tanstack/react-query"
import {
  Clock,
  Search,
  Trash2,
  ArrowRight,
  Filter,
  Calendar,
  X,
} from "lucide-react"
import { cn, formatRelativeTime, formatNumber } from "@/lib/utils"

interface SearchHistory {
  id: number
  query: string
  result_count: number
  click_count: number
  search_type: string
  created_at: string
}

// Mock data for demonstration
const mockHistory: SearchHistory[] = [
  {
    id: 1,
    query: "Go 并发编程",
    result_count: 156,
    click_count: 8,
    search_type: "fulltext",
    created_at: "2026-06-18T20:30:00Z",
  },
  {
    id: 2,
    query: "Elasticsearch 分词器配置",
    result_count: 89,
    click_count: 5,
    search_type: "fulltext",
    created_at: "2026-06-18T18:15:00Z",
  },
  {
    id: 3,
    query: "React 19 新特性",
    result_count: 234,
    click_count: 12,
    search_type: "fulltext",
    created_at: "2026-06-18T15:45:00Z",
  },
  {
    id: 4,
    query: "Kubernetes 部署最佳实践",
    result_count: 67,
    click_count: 3,
    search_type: "fulltext",
    created_at: "2026-06-18T10:20:00Z",
  },
  {
    id: 5,
    query: "TypeScript 泛型高级用法",
    result_count: 123,
    click_count: 7,
    search_type: "fulltext",
    created_at: "2026-06-17T22:00:00Z",
  },
  {
    id: 6,
    query: "Redis 缓存策略",
    result_count: 45,
    click_count: 2,
    search_type: "fulltext",
    created_at: "2026-06-17T16:30:00Z",
  },
  {
    id: 7,
    query: "Docker 多阶段构建",
    result_count: 78,
    click_count: 4,
    search_type: "fulltext",
    created_at: "2026-06-17T14:15:00Z",
  },
  {
    id: 8,
    query: "微服务架构设计模式",
    result_count: 189,
    click_count: 15,
    search_type: "fulltext",
    created_at: "2026-06-16T20:45:00Z",
  },
]

export function HistoryPage() {
  const navigate = useNavigate()
  const [selectedItems, setSelectedItems] = useState<number[]>([])
  const [filterType, setFilterType] = useState<string>("all")

  // In a real app, this would fetch from the API
  const { data: history = mockHistory, isLoading } = useQuery({
    queryKey: ["searchHistory"],
    queryFn: () => Promise.resolve(mockHistory),
  })

  const handleSearch = (query: string) => {
    navigate(`/search?q=${encodeURIComponent(query)}`)
  }

  const handleSelectItem = (id: number) => {
    setSelectedItems((prev) =>
      prev.includes(id) ? prev.filter((item) => item !== id) : [...prev, id]
    )
  }

  const handleSelectAll = () => {
    if (selectedItems.length === history.length) {
      setSelectedItems([])
    } else {
      setSelectedItems(history.map((item) => item.id))
    }
  }

  const handleDeleteSelected = () => {
    // In a real app, this would call the API
    console.log("Delete selected:", selectedItems)
    setSelectedItems([])
  }

  const handleClearAll = () => {
    // In a real app, this would call the API
    console.log("Clear all history")
  }

  const filteredHistory = filterType === "all"
    ? history
    : history.filter((item) => item.search_type === filterType)

  return (
    <div className="min-h-screen bg-black pt-20">
      <div className="max-w-4xl mx-auto px-4 py-8">
        {/* Header */}
        <div className="flex items-center justify-between mb-8">
          <div>
            <h1 className="text-3xl font-bold text-white mb-2">搜索历史</h1>
            <p className="text-white/40">
              查看您的搜索记录，快速重新搜索
            </p>
          </div>
          <button
            onClick={handleClearAll}
            className="flex items-center gap-2 px-4 py-2 rounded-xl bg-red-500/10 text-red-400 border border-red-500/20 hover:bg-red-500/20 transition-all"
          >
            <Trash2 className="w-4 h-4" />
            清空历史
          </button>
        </div>

        {/* Filters and actions */}
        <div className="flex items-center justify-between mb-6">
          <div className="flex items-center gap-2">
            <button
              onClick={() => setFilterType("all")}
              className={cn(
                "px-4 py-2 rounded-lg text-sm transition-all",
                filterType === "all"
                  ? "bg-blue-500/20 text-blue-400 border border-blue-500/30"
                  : "bg-white/5 text-white/60 border border-white/10 hover:bg-white/10"
              )}
            >
              全部
            </button>
            <button
              onClick={() => setFilterType("fulltext")}
              className={cn(
                "px-4 py-2 rounded-lg text-sm transition-all",
                filterType === "fulltext"
                  ? "bg-blue-500/20 text-blue-400 border border-blue-500/30"
                  : "bg-white/5 text-white/60 border border-white/10 hover:bg-white/10"
              )}
            >
              全文搜索
            </button>
            <button
              onClick={() => setFilterType("vector")}
              className={cn(
                "px-4 py-2 rounded-lg text-sm transition-all",
                filterType === "vector"
                  ? "bg-blue-500/20 text-blue-400 border border-blue-500/30"
                  : "bg-white/5 text-white/60 border border-white/10 hover:bg-white/10"
              )}
            >
              AI 搜索
            </button>
          </div>

          {selectedItems.length > 0 && (
            <div className="flex items-center gap-4">
              <span className="text-sm text-white/40">
                已选择 {selectedItems.length} 项
              </span>
              <button
                onClick={handleDeleteSelected}
                className="flex items-center gap-2 px-4 py-2 rounded-lg bg-red-500/10 text-red-400 border border-red-500/20 hover:bg-red-500/20 transition-all text-sm"
              >
                <Trash2 className="w-4 h-4" />
                删除选中
              </button>
            </div>
          )}
        </div>

        {/* History list */}
        {isLoading ? (
          <div className="space-y-4">
            {[1, 2, 3, 4, 5].map((i) => (
              <div
                key={i}
                className="p-4 rounded-xl bg-white/5 border border-white/10 animate-pulse"
              >
                <div className="h-5 bg-white/10 rounded w-1/3 mb-3" />
                <div className="h-4 bg-white/5 rounded w-1/4" />
              </div>
            ))}
          </div>
        ) : filteredHistory.length === 0 ? (
          <div className="text-center py-16">
            <Clock className="w-16 h-16 text-white/20 mx-auto mb-4" />
            <h3 className="text-xl font-medium text-white mb-2">
              暂无搜索历史
            </h3>
            <p className="text-white/40">
              您的搜索记录将显示在这里
            </p>
          </div>
        ) : (
          <div className="space-y-2">
            {/* Select all checkbox */}
            <div className="flex items-center gap-3 px-4 py-2">
              <input
                type="checkbox"
                checked={selectedItems.length === filteredHistory.length}
                onChange={handleSelectAll}
                className="w-4 h-4 rounded border-white/20 bg-white/5 text-blue-500 focus:ring-blue-500"
              />
              <span className="text-sm text-white/40">全选</span>
            </div>

            {filteredHistory.map((item) => (
              <div
                key={item.id}
                className={cn(
                  "flex items-center gap-4 p-4 rounded-xl border transition-all",
                  selectedItems.includes(item.id)
                    ? "bg-blue-500/10 border-blue-500/30"
                    : "bg-white/5 border-white/10 hover:bg-white/10"
                )}
              >
                {/* Checkbox */}
                <input
                  type="checkbox"
                  checked={selectedItems.includes(item.id)}
                  onChange={() => handleSelectItem(item.id)}
                  className="w-4 h-4 rounded border-white/20 bg-white/5 text-blue-500 focus:ring-blue-500"
                />

                {/* Search icon */}
                <Search className="w-5 h-5 text-white/40 flex-shrink-0" />

                {/* Content */}
                <div className="flex-1 min-w-0">
                  <button
                    onClick={() => handleSearch(item.query)}
                    className="text-white font-medium hover:text-blue-400 transition-colors"
                  >
                    {item.query}
                  </button>
                  <div className="flex items-center gap-4 mt-1 text-sm text-white/40">
                    <span>{formatNumber(item.result_count)} 个结果</span>
                    <span>{item.click_count} 次点击</span>
                    <span>{formatRelativeTime(item.created_at)}</span>
                  </div>
                </div>

                {/* Arrow */}
                <button
                  onClick={() => handleSearch(item.query)}
                  className="p-2 rounded-lg hover:bg-white/10 transition-colors"
                >
                  <ArrowRight className="w-5 h-5 text-white/40" />
                </button>
              </div>
            ))}
          </div>
        )}

        {/* Pagination */}
        {filteredHistory.length > 0 && (
          <div className="flex items-center justify-center gap-2 mt-8">
            <button className="px-4 py-2 rounded-lg bg-white/5 text-white/60 border border-white/10 hover:bg-white/10 transition-all">
              上一页
            </button>
            <button className="px-4 py-2 rounded-lg bg-blue-500/20 text-blue-400 border border-blue-500/30">
              1
            </button>
            <button className="px-4 py-2 rounded-lg bg-white/5 text-white/60 border border-white/10 hover:bg-white/10 transition-all">
              2
            </button>
            <button className="px-4 py-2 rounded-lg bg-white/5 text-white/60 border border-white/10 hover:bg-white/10 transition-all">
              3
            </button>
            <button className="px-4 py-2 rounded-lg bg-white/5 text-white/60 border border-white/10 hover:bg-white/10 transition-all">
              下一页
            </button>
          </div>
        )}
      </div>
    </div>
  )
}