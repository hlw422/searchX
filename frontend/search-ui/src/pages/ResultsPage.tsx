import { useState, useEffect } from 'react'
import { useSearchParams, useNavigate } from 'react-router-dom'
import { 
  Search, 
  Filter, 
  SortAsc, 
  Clock, 
  TrendingUp, 
  FileText, 
  ExternalLink,
  Heart,
  Share2,
  ChevronLeft,
  ChevronRight
} from 'lucide-react'
import { cn } from '../lib/utils'

interface SearchResult {
  id: string
  uuid: string
  title: string
  summary: string
  content_type: string
  author: {
    id: string
    name: string
    avatar?: string
  }
  category?: {
    id: string
    name: string
    path?: string
  }
  tags: string[]
  source_url?: string
  image?: string
  view_count: number
  like_count: number
  score: number
  highlights?: Record<string, string[]>
  published_at?: string
}

interface SearchResponse {
  items: SearchResult[]
  total: number
  page: number
  size: number
  took: number
  suggestions?: string[]
}

export function ResultsPage() {
  const [searchParams] = useSearchParams()
  const navigate = useNavigate()
  const query = searchParams.get('q') || ''
  const [results, setResults] = useState<SearchResponse | null>(null)
  const [loading, setLoading] = useState(false)
  const [page, setPage] = useState(1)
  const [sort, setSort] = useState('relevance')
  const [filters, setFilters] = useState<Record<string, string>>({})
  const [showFilters, setShowFilters] = useState(false)

  // Fetch search results
  useEffect(() => {
    const fetchResults = async () => {
      if (!query) return

      setLoading(true)
      try {
        const params = new URLSearchParams({
          query,
          page: page.toString(),
          size: '10',
          sort,
          ...filters
        })

        const response = await fetch('/api/v1/search', {
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify({
            query,
            page,
            size: 10,
            sort,
            filters
          })
        })

        const data = await response.json()
        if (data.code === 0) {
          setResults(data.data)
        }
      } catch (error) {
        console.error('Search failed:', error)
      } finally {
        setLoading(false)
      }
    }

    fetchResults()
  }, [query, page, sort, filters])

  // Handle new search
  const handleSearch = (newQuery: string) => {
    navigate(`/search?q=${encodeURIComponent(newQuery)}`)
  }

  // Format date
  const formatDate = (dateString?: string) => {
    if (!dateString) return ''
    const date = new Date(dateString)
    return date.toLocaleDateString('zh-CN', {
      year: 'numeric',
      month: 'long',
      day: 'numeric'
    })
  }

  // Highlight text
  const highlightText = (text: string, highlights?: string[]) => {
    if (!highlights || highlights.length === 0) {
      return <span>{text}</span>
    }

    const highlighted = highlights[0] || text
    return (
      <span dangerouslySetInnerHTML={{ __html: highlighted }} />
    )
  }

  return (
    <div className="min-h-screen pt-4 pb-20">
      <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
        {/* Search Header */}
        <div className="glass-card p-4 mb-6">
          <div className="flex items-center space-x-4">
            <div className="flex-1 relative">
              <Search className="absolute left-4 top-1/2 transform -translate-y-1/2 w-5 h-5 text-gray-400" />
              <input
                type="text"
                defaultValue={query}
                onKeyDown={(e) => {
                  if (e.key === 'Enter') {
                    handleSearch(e.currentTarget.value)
                  }
                }}
                placeholder="搜索文章、文档、知识库..."
                className="w-full bg-transparent border-none outline-none text-white placeholder-gray-400 pl-12 pr-4 py-3 text-lg"
              />
            </div>
            <button
              onClick={() => setShowFilters(!showFilters)}
              className={cn(
                'flex items-center space-x-2 px-4 py-2 rounded-lg transition-all duration-200',
                showFilters
                  ? 'bg-white/10 text-white'
                  : 'text-gray-400 hover:text-white hover:bg-white/5'
              )}
            >
              <Filter className="w-4 h-4" />
              <span>筛选</span>
            </button>
          </div>

          {/* Filters */}
          {showFilters && (
            <div className="mt-4 pt-4 border-t border-white/10">
              <div className="grid grid-cols-2 md:grid-cols-4 gap-4">
                {/* Content Type Filter */}
                <div>
                  <label className="text-sm text-gray-400 mb-2 block">内容类型</label>
                  <select
                    value={filters.type || ''}
                    onChange={(e) => setFilters({ ...filters, type: e.target.value })}
                    className="w-full bg-white/5 border border-white/10 rounded-lg px-3 py-2 text-white"
                  >
                    <option value="">全部</option>
                    <option value="article">文章</option>
                    <option value="document">文档</option>
                    <option value="wiki">Wiki</option>
                    <option value="code">代码</option>
                  </select>
                </div>

                {/* Date Range Filter */}
                <div>
                  <label className="text-sm text-gray-400 mb-2 block">时间范围</label>
                  <select
                    value={filters.dateRange || ''}
                    onChange={(e) => setFilters({ ...filters, dateRange: e.target.value })}
                    className="w-full bg-white/5 border border-white/10 rounded-lg px-3 py-2 text-white"
                  >
                    <option value="">不限</option>
                    <option value="day">最近一天</option>
                    <option value="week">最近一周</option>
                    <option value="month">最近一月</option>
                    <option value="year">最近一年</option>
                  </select>
                </div>

                {/* Sort */}
                <div>
                  <label className="text-sm text-gray-400 mb-2 block">排序方式</label>
                  <select
                    value={sort}
                    onChange={(e) => setSort(e.target.value)}
                    className="w-full bg-white/5 border border-white/10 rounded-lg px-3 py-2 text-white"
                  >
                    <option value="relevance">相关性</option>
                    <option value="time">时间</option>
                    <option value="hot">热度</option>
                  </select>
                </div>

                {/* Clear Filters */}
                <div className="flex items-end">
                  <button
                    onClick={() => setFilters({})}
                    className="w-full bg-white/5 border border-white/10 rounded-lg px-3 py-2 text-gray-400 hover:text-white hover:bg-white/10 transition-all duration-200"
                  >
                    清除筛选
                  </button>
                </div>
              </div>
            </div>
          )}
        </div>

        {/* Results */}
        {loading ? (
          <div className="flex items-center justify-center py-20">
            <div className="animate-spin rounded-full h-8 w-8 border-b-2 border-white"></div>
          </div>
        ) : results ? (
          <div>
            {/* Results Header */}
            <div className="flex items-center justify-between mb-6">
              <div className="text-sm text-gray-400">
                找到 <span className="text-white font-medium">{results.total}</span> 个结果
                <span className="ml-2">（用时 {results.took}ms）</span>
              </div>
            </div>

            {/* Results List */}
            <div className="space-y-4">
              {results.items.map((result) => (
                <div
                  key={result.id}
                  className="glass-card p-6 hover:bg-white/5 transition-all duration-200 cursor-pointer"
                  onClick={() => navigate(`/content/${result.uuid}`)}
                >
                  <div className="flex items-start justify-between">
                    <div className="flex-1">
                      {/* Title */}
                      <h3 className="text-lg font-medium text-white mb-2 hover:text-blue-400 transition-colors">
                        {highlightText(result.title, result.highlights?.title)}
                      </h3>

                      {/* Summary */}
                      <p className="text-gray-400 text-sm mb-4 line-clamp-2">
                        {highlightText(result.summary, result.highlights?.summary)}
                      </p>

                      {/* Meta */}
                      <div className="flex items-center space-x-4 text-xs text-gray-500">
                        {result.author && (
                          <span className="flex items-center space-x-1">
                            <div className="w-4 h-4 rounded-full bg-gradient-to-br from-blue-500 to-purple-500"></div>
                            <span>{result.author.name}</span>
                          </span>
                        )}
                        {result.category && (
                          <span className="flex items-center space-x-1">
                            <FileText className="w-3 h-3" />
                            <span>{result.category.name}</span>
                          </span>
                        )}
                        {result.published_at && (
                          <span className="flex items-center space-x-1">
                            <Clock className="w-3 h-3" />
                            <span>{formatDate(result.published_at)}</span>
                          </span>
                        )}
                        <span className="flex items-center space-x-1">
                          <TrendingUp className="w-3 h-3" />
                          <span>{result.view_count} 浏览</span>
                        </span>
                      </div>

                      {/* Tags */}
                      {result.tags && result.tags.length > 0 && (
                        <div className="flex flex-wrap gap-2 mt-3">
                          {result.tags.slice(0, 5).map((tag) => (
                            <span
                              key={tag}
                              className="px-2 py-1 bg-white/5 rounded text-xs text-gray-400"
                            >
                              {tag}
                            </span>
                          ))}
                        </div>
                      )}
                    </div>

                    {/* Actions */}
                    <div className="flex items-center space-x-2 ml-4">
                      <button className="p-2 text-gray-400 hover:text-white hover:bg-white/10 rounded-lg transition-all duration-200">
                        <Heart className="w-4 h-4" />
                      </button>
                      <button className="p-2 text-gray-400 hover:text-white hover:bg-white/10 rounded-lg transition-all duration-200">
                        <Share2 className="w-4 h-4" />
                      </button>
                      {result.source_url && (
                        <a
                          href={result.source_url}
                          target="_blank"
                          rel="noopener noreferrer"
                          className="p-2 text-gray-400 hover:text-white hover:bg-white/10 rounded-lg transition-all duration-200"
                          onClick={(e) => e.stopPropagation()}
                        >
                          <ExternalLink className="w-4 h-4" />
                        </a>
                      )}
                    </div>
                  </div>
                </div>
              ))}
            </div>

            {/* Pagination */}
            {results.total > results.size && (
              <div className="flex items-center justify-center space-x-4 mt-8">
                <button
                  onClick={() => setPage(prev => Math.max(1, prev - 1))}
                  disabled={page === 1}
                  className="flex items-center space-x-2 px-4 py-2 rounded-lg bg-white/5 text-gray-400 hover:text-white hover:bg-white/10 disabled:opacity-50 disabled:cursor-not-allowed transition-all duration-200"
                >
                  <ChevronLeft className="w-4 h-4" />
                  <span>上一页</span>
                </button>
                <span className="text-gray-400">
                  第 {page} 页，共 {Math.ceil(results.total / results.size)} 页
                </span>
                <button
                  onClick={() => setPage(prev => prev + 1)}
                  disabled={page >= Math.ceil(results.total / results.size)}
                  className="flex items-center space-x-2 px-4 py-2 rounded-lg bg-white/5 text-gray-400 hover:text-white hover:bg-white/10 disabled:opacity-50 disabled:cursor-not-allowed transition-all duration-200"
                >
                  <span>下一页</span>
                  <ChevronRight className="w-4 h-4" />
                </button>
              </div>
            )}

            {/* Suggestions */}
            {results.suggestions && results.suggestions.length > 0 && (
              <div className="mt-8">
                <h3 className="text-sm text-gray-400 mb-3">相关搜索</h3>
                <div className="flex flex-wrap gap-2">
                  {results.suggestions.map((suggestion) => (
                    <button
                      key={suggestion}
                      onClick={() => handleSearch(suggestion)}
                      className="px-4 py-2 bg-white/5 rounded-full text-sm text-gray-300 hover:bg-white/10 hover:text-white transition-all duration-200"
                    >
                      {suggestion}
                    </button>
                  ))}
                </div>
              </div>
            )}
          </div>
        ) : (
          <div className="text-center py-20">
            <Search className="w-12 h-12 text-gray-400 mx-auto mb-4" />
            <h3 className="text-lg text-gray-400 mb-2">输入关键词开始搜索</h3>
            <p className="text-sm text-gray-500">
              支持全文搜索、拼音搜索、同义词搜索
            </p>
          </div>
        )}
      </div>
    </div>
  )
}