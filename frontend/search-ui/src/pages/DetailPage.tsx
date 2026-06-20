import { useState } from "react"
import { useParams, useNavigate } from "react-router-dom"
import { useQuery } from "@tanstack/react-query"
import {
  ArrowLeft,
  Clock,
  Eye,
  Heart,
  Share2,
  Bookmark,
  Tag,
  User,
  Calendar,
  FileText,
  BookOpen,
  Code,
  File,
  MessageSquare,
  ThumbsUp,
} from "lucide-react"
import { cn, formatDate, formatNumber, formatRelativeTime, getContentTypeColor, getContentTypeIcon } from "@/lib/utils"

interface Content {
  id: number
  uuid: string
  title: string
  slug: string
  summary: string
  content: string
  content_type: string
  status: string
  author: {
    id: number
    username: string
    nickname: string
    avatar: string
  }
  category: {
    id: number
    name: string
    path: string
  }
  tags: Array<{
    id: number
    name: string
    slug: string
    color: string
  }>
  view_count: number
  like_count: number
  comment_count: number
  favorite_count: number
  published_at: string
  created_at: string
}

// Mock data for demonstration
const mockContent: Content = {
  id: 1,
  uuid: "abc123",
  title: "深入理解 Go 语言的并发编程模式",
  slug: "understanding-go-concurrency-patterns",
  summary: "本文深入探讨 Go 语言中的并发编程模式，包括 Goroutine、Channel、Select 等核心概念，以及常见的并发设计模式如 Fan-in、Fan-out、Pipeline 等。",
  content: `
# 深入理解 Go 语言的并发编程模式

## 引言

Go 语言以其简洁的并发编程模型而闻名。通过 Goroutine 和 Channel，Go 提供了一种优雅的方式来编写并发程序。

## Goroutine 基础

Goroutine 是 Go 语言中的轻量级线程。创建一个 Goroutine 非常简单，只需要在函数调用前加上 \`go\` 关键字。

\`\`\`go
func main() {
    go func() {
        fmt.Println("Hello from Goroutine")
    }()
    time.Sleep(time.Second)
}
\`\`\`

## Channel 通信

Channel 是 Goroutine 之间通信的桥梁。通过 Channel，我们可以安全地在多个 Goroutine 之间传递数据。

\`\`\`go
ch := make(chan int)
go func() {
    ch <- 42
}()
value := <-ch
fmt.Println(value) // 42
\`\`\`

## 常见并发模式

### Fan-out/Fan-in

Fan-out 模式将任务分发给多个 Goroutine 并行处理，Fan-in 则将多个 Channel 的结果合并到一个 Channel。

### Pipeline

Pipeline 模式将处理流程分成多个阶段，每个阶段由一组 Goroutine 组成，通过 Channel 连接。

### Worker Pool

Worker Pool 模式限制同时运行的 Goroutine 数量，避免资源耗尽。

## 总结

Go 语言的并发编程模型简洁而强大。通过合理使用 Goroutine 和 Channel，我们可以编写出高效、安全的并发程序。
  `,
  content_type: "article",
  status: "published",
  author: {
    id: 1,
    username: "gopher",
    nickname: "Go 语言专家",
    avatar: "",
  },
  category: {
    id: 1,
    name: "编程语言",
    path: "programming/languages",
  },
  tags: [
    { id: 1, name: "Go", slug: "go", color: "#00ADD8" },
    { id: 2, name: "并发编程", slug: "concurrency", color: "#FF6B6B" },
    { id: 3, name: "Goroutine", slug: "goroutine", color: "#4ECDC4" },
  ],
  view_count: 12580,
  like_count: 342,
  comment_count: 56,
  favorite_count: 189,
  published_at: "2026-06-15T10:00:00Z",
  created_at: "2026-06-14T08:30:00Z",
}

const getIcon = (type: string) => {
  switch (type) {
    case "article":
      return <FileText className="w-5 h-5" />
    case "document":
      return <File className="w-5 h-5" />
    case "wiki":
      return <BookOpen className="w-5 h-5" />
    case "code":
      return <Code className="w-5 h-5" />
    default:
      return <File className="w-5 h-5" />
  }
}

export function DetailPage() {
  const { id } = useParams<{ id: string }>()
  const navigate = useNavigate()
  const [isLiked, setIsLiked] = useState(false)
  const [isFavorited, setIsFavorited] = useState(false)

  // In a real app, this would fetch from the API
  const { data: content = mockContent, isLoading } = useQuery({
    queryKey: ["content", id],
    queryFn: () => Promise.resolve(mockContent),
  })

  const handleLike = () => {
    setIsLiked(!isLiked)
  }

  const handleFavorite = () => {
    setIsFavorited(!isFavorited)
  }

  const handleShare = () => {
    navigator.clipboard.writeText(window.location.href)
    // Show toast notification
  }

  if (isLoading) {
    return (
      <div className="min-h-screen bg-black pt-20">
        <div className="max-w-4xl mx-auto px-4">
          <div className="animate-pulse">
            <div className="h-8 bg-white/10 rounded w-3/4 mb-4" />
            <div className="h-4 bg-white/5 rounded w-1/2 mb-8" />
            <div className="space-y-4">
              {[1, 2, 3, 4, 5].map((i) => (
                <div key={i} className="h-4 bg-white/5 rounded" />
              ))}
            </div>
          </div>
        </div>
      </div>
    )
  }

  return (
    <div className="min-h-screen bg-black pt-20">
      <div className="max-w-4xl mx-auto px-4 py-8">
        {/* Back button */}
        <button
          onClick={() => navigate(-1)}
          className="flex items-center gap-2 text-white/60 hover:text-white mb-8 transition-colors"
        >
          <ArrowLeft className="w-4 h-4" />
          返回
        </button>

        {/* Article header */}
        <header className="mb-8">
          {/* Content type badge */}
          <div className="flex items-center gap-2 mb-4">
            <span
              className={cn(
                "inline-flex items-center gap-1.5 px-3 py-1 rounded-full text-sm font-medium border",
                getContentTypeColor(content.content_type)
              )}
            >
              {getIcon(content.content_type)}
              {content.content_type}
            </span>
          </div>

          {/* Title */}
          <h1 className="text-4xl font-bold text-white mb-4 leading-tight">
            {content.title}
          </h1>

          {/* Summary */}
          <p className="text-lg text-white/60 mb-6">{content.summary}</p>

          {/* Meta info */}
          <div className="flex flex-wrap items-center gap-6 text-sm text-white/40">
            {/* Author */}
            <div className="flex items-center gap-2">
              <div className="w-8 h-8 rounded-full bg-gradient-to-br from-blue-500 to-purple-600 flex items-center justify-center">
                {content.author.avatar ? (
                  <img
                    src={content.author.avatar}
                    alt={content.author.nickname}
                    className="w-8 h-8 rounded-full"
                  />
                ) : (
                  <User className="w-4 h-4 text-white" />
                )}
              </div>
              <span className="text-white/60">{content.author.nickname}</span>
            </div>

            {/* Date */}
            <div className="flex items-center gap-1">
              <Calendar className="w-4 h-4" />
              <span>{formatDate(content.published_at)}</span>
            </div>

            {/* Reading time */}
            <div className="flex items-center gap-1">
              <Clock className="w-4 h-4" />
              <span>5 分钟阅读</span>
            </div>

            {/* Views */}
            <div className="flex items-center gap-1">
              <Eye className="w-4 h-4" />
              <span>{formatNumber(content.view_count)} 阅读</span>
            </div>
          </div>
        </header>

        {/* Tags */}
        <div className="flex flex-wrap gap-2 mb-8">
          {content.tags.map((tag) => (
            <button
              key={tag.id}
              onClick={() => navigate(`/search?q=${tag.name}`)}
              className="inline-flex items-center gap-1 px-3 py-1 rounded-full text-sm bg-white/5 border border-white/10 text-white/60 hover:bg-white/10 hover:text-white transition-all"
            >
              <Tag className="w-3 h-3" />
              {tag.name}
            </button>
          ))}
        </div>

        {/* Article content */}
        <article className="prose prose-invert prose-lg max-w-none">
          <div
            className="text-white/80 leading-relaxed"
            dangerouslySetInnerHTML={{ __html: content.content.replace(/\n/g, "<br />") }}
          />
        </article>

        {/* Actions */}
        <div className="flex items-center justify-between mt-12 pt-8 border-t border-white/10">
          <div className="flex items-center gap-4">
            <button
              onClick={handleLike}
              className={cn(
                "flex items-center gap-2 px-4 py-2 rounded-xl transition-all",
                isLiked
                  ? "bg-red-500/20 text-red-400 border border-red-500/30"
                  : "bg-white/5 text-white/60 border border-white/10 hover:bg-white/10 hover:text-white"
              )}
            >
              <Heart className={cn("w-5 h-5", isLiked && "fill-current")} />
              <span>{formatNumber(content.like_count + (isLiked ? 1 : 0))}</span>
            </button>

            <button
              onClick={handleFavorite}
              className={cn(
                "flex items-center gap-2 px-4 py-2 rounded-xl transition-all",
                isFavorited
                  ? "bg-yellow-500/20 text-yellow-400 border border-yellow-500/30"
                  : "bg-white/5 text-white/60 border border-white/10 hover:bg-white/10 hover:text-white"
              )}
            >
              <Bookmark className={cn("w-5 h-5", isFavorited && "fill-current")} />
              <span>{formatNumber(content.favorite_count + (isFavorited ? 1 : 0))}</span>
            </button>

            <button className="flex items-center gap-2 px-4 py-2 rounded-xl bg-white/5 text-white/60 border border-white/10 hover:bg-white/10 hover:text-white transition-all">
              <MessageSquare className="w-5 h-5" />
              <span>{formatNumber(content.comment_count)}</span>
            </button>
          </div>

          <button
            onClick={handleShare}
            className="flex items-center gap-2 px-4 py-2 rounded-xl bg-white/5 text-white/60 border border-white/10 hover:bg-white/10 hover:text-white transition-all"
          >
            <Share2 className="w-5 h-5" />
            分享
          </button>
        </div>

        {/* Related content */}
        <section className="mt-12">
          <h2 className="text-2xl font-bold text-white mb-6">相关内容</h2>
          <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
            {[1, 2, 3, 4].map((i) => (
              <div
                key={i}
                className="p-4 rounded-xl bg-white/5 border border-white/10 hover:bg-white/10 transition-all cursor-pointer"
              >
                <h3 className="text-white font-medium mb-2">
                  相关文章标题 {i}
                </h3>
                <p className="text-sm text-white/40 line-clamp-2">
                  这是相关文章的简短描述，展示了文章的主要内容...
                </p>
              </div>
            ))}
          </div>
        </section>
      </div>
    </div>
  )
}