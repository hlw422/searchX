import { useState } from "react"
import { useNavigate } from "react-router-dom"
import { useQuery } from "@tanstack/react-query"
import {
  Bookmark,
  Search,
  Trash2,
  Filter,
  Grid,
  List,
  Eye,
  Heart,
  Clock,
  Tag,
  FileText,
  BookOpen,
  Code,
  File,
} from "lucide-react"
import { cn, formatDate, formatNumber, formatRelativeTime, getContentTypeColor } from "@/lib/utils"

interface FavoriteContent {
  id: number
  title: string
  summary: string
  content_type: string
  author: {
    nickname: string
    avatar: string
  }
  tags: Array<{
    id: number
    name: string
    color: string
  }>
  view_count: number
  like_count: number
  published_at: string
  favorited_at: string
}

// Mock data for demonstration
const mockFavorites: FavoriteContent[] = [
  {
    id: 1,
    title: "深入理解 Go 语言的并发编程模式",
    summary: "本文深入探讨 Go 语言中的并发编程模式，包括 Goroutine、Channel、Select 等核心概念。",
    content_type: "article",
    author: { nickname: "Go 语言专家", avatar: "" },
    tags: [
      { id: 1, name: "Go", color: "#00ADD8" },
      { id: 2, name: "并发编程", color: "#FF6B6B" },
    ],
    view_count: 12580,
    like_count: 342,
    published_at: "2026-06-15T10:00:00Z",
    favorited_at: "2026-06-18T20:30:00Z",
  },
  {
    id: 2,
    title: "Elasticsearch 8.x 新特性与最佳实践",
    summary: "探索 Elasticsearch 8.x 的新功能，包括向量搜索、改进的安全性和性能优化。",
    content_type: "document",
    author: { nickname: "搜索引擎专家", avatar: "" },
    tags: [
      { id: 3, name: "Elasticsearch", color: "#FED10A" },
      { id: 4, name: "搜索", color: "#4ECDC4" },
    ],
    view_count: 8920,
    like_count: 256,
    published_at: "2026-06-14T15:30:00Z",
    favorited_at: "2026-06-18T18:15:00Z",
  },
  {
    id: 3,
    title: "React 19 Server Components 深度解析",
    summary: "详解 React 19 Server Components 的工作原理、使用场景和最佳实践。",
    content_type: "wiki",
    author: { nickname: "前端架构师", avatar: "" },
    tags: [
      { id: 5, name: "React", color: "#61DAFB" },
      { id: 6, name: "前端", color: "#FF6B6B" },
    ],
    view_count: 15670,
    like_count: 489,
    published_at: "2026-06-13T09:00:00Z",
    favorited_at: "2026-06-17T22:00:00Z",
  },
  {
    id: 4,
    title: "Kubernetes 微服务部署实战指南",
    summary: "从零开始学习 Kubernetes 微服务部署，涵盖服务发现、负载均衡、自动扩缩容等核心概念。",
    content_type: "article",
    author: { nickname: "DevOps 工程师", avatar: "" },
    tags: [
      { id: 7, name: "Kubernetes", color: "#326CE5" },
      { id: 8, name: "微服务", color: "#4ECDC4" },
    ],
    view_count: 9840,
    like_count: 312,
    published_at: "2026-06-12T14:00:00Z",
    favorited_at: "2026-06-17T16:30:00Z",
  },
  {
    id: 5,
    title: "TypeScript 高级类型系统详解",
    summary: "深入探讨 TypeScript 的高级类型特性，包括条件类型、映射类型、模板字面量类型等。",
    content_type: "code",
    author: { nickname: "TypeScript 专家", avatar: "" },
    tags: [
      { id: 9, name: "TypeScript", color: "#3178C6" },
      { id: 10, name: "类型系统", color: "#FF6B6B" },
    ],
    view_count: 11230,
    like_count: 378,
    published_at: "2026-06-11T11:00:00Z",
    favorited_at: "2026-06-16T20:45:00Z",
  },
]

const getIcon = (type: string) => {
  switch (type) {
    case "article":
      return <FileText className="w-4 h-4" />
    case "document":
      return <File className="w-4 h-4" />
    case "wiki":
      return <BookOpen className="w-4 h-4" />
    case "code":
      return <Code className="w-4 h-4" />
    default:
      return <File className="w-4 h-4" />
  }
}

export function FavoritesPage() {
  const navigate = useNavigate()
  const [viewMode, setViewMode] = useState<"grid" | "list">("grid")
  const [filterType, setFilterType] = useState<string>("all")
  const [selectedItems, setSelectedItems] = useState<number[]>([])

  // In a real app, this would fetch from the API
  const { data: favorites = mockFavorites, isLoading } = useQuery({
    queryKey: ["favorites"],
    queryFn: () => Promise.resolve(mockFavorites),
  })

  const handleRemoveFavorite = (id: number) => {
    // In a real app, this would call the API
    console.log("Remove favorite:", id)
  }

  const handleSelectItem = (id: number) => {
    setSelectedItems((prev) =>
      prev.includes(id) ? prev.filter((item) => item !== id) : [...prev, id]
    )
  }

  const handleDeleteSelected = () => {
    // In a real app, this would call the API
    console.log("Delete selected favorites:", selectedItems)
    setSelectedItems([])
  }

  const filteredFavorites = filterType === "all"
    ? favorites
    : favorites.filter((item) => item.content_type === filterType)

  return (
    <div className="min-h-screen bg-black pt-20">
      <div className="max-w-6xl mx-auto px-4 py-8">
        {/* Header */}
        <div className="flex items-center justify-between mb-8">
          <div>
            <h1 className="text-3xl font-bold text-white mb-2">我的收藏</h1>
            <p className="text-white/40">
              管理您收藏的内容，随时回顾
            </p>
          </div>
          <div className="flex items-center gap-2">
            <button
              onClick={() => setViewMode("grid")}
              className={cn(
                "p-2 rounded-lg transition-all",
                viewMode === "grid"
                  ? "bg-blue-500/20 text-blue-400"
                  : "bg-white/5 text-white/60 hover:bg-white/10"
              )}
            >
              <Grid className="w-5 h-5" />
            </button>
            <button
              onClick={() => setViewMode("list")}
              className={cn(
                "p-2 rounded-lg transition-all",
                viewMode === "list"
                  ? "bg-blue-500/20 text-blue-400"
                  : "bg-white/5 text-white/60 hover:bg-white/10"
              )}
            >
              <List className="w-5 h-5" />
            </button>
          </div>
        </div>

        {/* Filters */}
        <div className="flex items-center justify-between mb-6">
          <div className="flex items-center gap-2">
            {["all", "article", "document", "wiki", "code"].map((type) => (
              <button
                key={type}
                onClick={() => setFilterType(type)}
                className={cn(
                  "px-4 py-2 rounded-lg text-sm transition-all",
                  filterType === type
                    ? "bg-blue-500/20 text-blue-400 border border-blue-500/30"
                    : "bg-white/5 text-white/60 border border-white/10 hover:bg-white/10"
                )}
              >
                {type === "all" ? "全部" : type}
              </button>
            ))}
          </div>

          {selectedItems.length > 0 && (
            <button
              onClick={handleDeleteSelected}
              className="flex items-center gap-2 px-4 py-2 rounded-lg bg-red-500/10 text-red-400 border border-red-500/20 hover:bg-red-500/20 transition-all text-sm"
            >
              <Trash2 className="w-4 h-4" />
              取消收藏 ({selectedItems.length})
            </button>
          )}
        </div>

        {/* Content */}
        {isLoading ? (
          <div
            className={cn(
              "grid gap-4",
              viewMode === "grid"
                ? "grid-cols-1 md:grid-cols-2 lg:grid-cols-3"
                : "grid-cols-1"
            )}
          >
            {[1, 2, 3, 4, 5, 6].map((i) => (
              <div
                key={i}
                className="p-4 rounded-xl bg-white/5 border border-white/10 animate-pulse"
              >
                <div className="h-5 bg-white/10 rounded w-3/4 mb-3" />
                <div className="h-4 bg-white/5 rounded w-full mb-2" />
                <div className="h-4 bg-white/5 rounded w-2/3" />
              </div>
            ))}
          </div>
        ) : filteredFavorites.length === 0 ? (
          <div className="text-center py-16">
            <Bookmark className="w-16 h-16 text-white/20 mx-auto mb-4" />
            <h3 className="text-xl font-medium text-white mb-2">
              暂无收藏内容
            </h3>
            <p className="text-white/40">
              浏览内容时点击收藏按钮添加到这里
            </p>
          </div>
        ) : viewMode === "grid" ? (
          <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
            {filteredFavorites.map((item) => (
              <div
                key={item.id}
                className="group p-4 rounded-xl bg-white/5 border border-white/10 hover:bg-white/10 transition-all cursor-pointer"
                onClick={() => navigate(`/content/${item.id}`)}
              >
                {/* Header */}
                <div className="flex items-start justify-between mb-3">
                  <span
                    className={cn(
                      "inline-flex items-center gap-1 px-2 py-1 rounded text-xs font-medium border",
                      getContentTypeColor(item.content_type)
                    )}
                  >
                    {getIcon(item.content_type)}
                    {item.content_type}
                  </span>
                  <button
                    onClick={(e) => {
                      e.stopPropagation()
                      handleRemoveFavorite(item.id)
                    }}
                    className="p-1 rounded hover:bg-white/10 transition-colors"
                  >
                    <Bookmark className="w-4 h-4 text-yellow-400 fill-yellow-400" />
                  </button>
                </div>

                {/* Title */}
                <h3 className="text-white font-medium mb-2 group-hover:text-blue-400 transition-colors line-clamp-2">
                  {item.title}
                </h3>

                {/* Summary */}
                <p className="text-sm text-white/40 mb-3 line-clamp-2">
                  {item.summary}
                </p>

                {/* Tags */}
                <div className="flex flex-wrap gap-1 mb-3">
                  {item.tags.slice(0, 3).map((tag) => (
                    <span
                      key={tag.id}
                      className="px-2 py-0.5 rounded text-xs bg-white/5 text-white/40"
                    >
                      {tag.name}
                    </span>
                  ))}
                </div>

                {/* Meta */}
                <div className="flex items-center justify-between text-xs text-white/30">
                  <div className="flex items-center gap-3">
                    <span className="flex items-center gap-1">
                      <Eye className="w-3 h-3" />
                      {formatNumber(item.view_count)}
                    </span>
                    <span className="flex items-center gap-1">
                      <Heart className="w-3 h-3" />
                      {formatNumber(item.like_count)}
                    </span>
                  </div>
                  <span className="flex items-center gap-1">
                    <Clock className="w-3 h-3" />
                    {formatRelativeTime(item.favorited_at)}
                  </span>
                </div>
              </div>
            ))}
          </div>
        ) : (
          <div className="space-y-2">
            {filteredFavorites.map((item) => (
              <div
                key={item.id}
                className="flex items-center gap-4 p-4 rounded-xl bg-white/5 border border-white/10 hover:bg-white/10 transition-all cursor-pointer"
                onClick={() => navigate(`/content/${item.id}`)}
              >
                {/* Checkbox */}
                <input
                  type="checkbox"
                  checked={selectedItems.includes(item.id)}
                  onChange={() => handleSelectItem(item.id)}
                  onClick={(e) => e.stopPropagation()}
                  className="w-4 h-4 rounded border-white/20 bg-white/5 text-blue-500 focus:ring-blue-500"
                />

                {/* Icon */}
                <span
                  className={cn(
                    "p-2 rounded-lg",
                    getContentTypeColor(item.content_type)
                  )}
                >
                  {getIcon(item.content_type)}
                </span>

                {/* Content */}
                <div className="flex-1 min-w-0">
                  <h3 className="text-white font-medium mb-1 truncate">
                    {item.title}
                  </h3>
                  <div className="flex items-center gap-4 text-sm text-white/40">
                    <span>{item.author.nickname}</span>
                    <span className="flex items-center gap-1">
                      <Eye className="w-3 h-3" />
                      {formatNumber(item.view_count)}
                    </span>
                    <span className="flex items-center gap-1">
                      <Heart className="w-3 h-3" />
                      {formatNumber(item.like_count)}
                    </span>
                    <span className="flex items-center gap-1">
                      <Clock className="w-3 h-3" />
                      {formatRelativeTime(item.favorited_at)}
                    </span>
                  </div>
                </div>

                {/* Remove button */}
                <button
                  onClick={(e) => {
                    e.stopPropagation()
                    handleRemoveFavorite(item.id)
                  }}
                  className="p-2 rounded-lg hover:bg-white/10 transition-colors"
                >
                  <Bookmark className="w-5 h-5 text-yellow-400 fill-yellow-400" />
                </button>
              </div>
            ))}
          </div>
        )}

        {/* Pagination */}
        {filteredFavorites.length > 0 && (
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
              下一页
            </button>
          </div>
        )}
      </div>
    </div>
  )
}