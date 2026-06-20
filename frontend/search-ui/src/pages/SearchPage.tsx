import { useState, useEffect, useRef } from 'react'
import { useNavigate } from 'react-router-dom'
import { Search, TrendingUp, Clock, Sparkles, ArrowRight } from 'lucide-react'
import { cn } from '../lib/utils'

interface Suggestion {
  text: string
  score: number
}

interface HotKeyword {
  keyword: string
  search_count: number
  trend_score: number
  rank: number
}

export function SearchPage() {
  const [query, setQuery] = useState('')
  const [suggestions, setSuggestions] = useState<Suggestion[]>([])
  const [hotKeywords, setHotKeywords] = useState<HotKeyword[]>([])
  const [showSuggestions, setShowSuggestions] = useState(false)
  const [selectedIndex, setSelectedIndex] = useState(-1)
  const inputRef = useRef<HTMLInputElement>(null)
  const navigate = useNavigate()

  // Fetch suggestions
  useEffect(() => {
    const fetchSuggestions = async () => {
      if (query.length < 2) {
        setSuggestions([])
        return
      }

      try {
        const response = await fetch(`/api/v1/search/suggest?q=${encodeURIComponent(query)}&size=8`)
        const data = await response.json()
        if (data.code === 0) {
          setSuggestions(data.data || [])
        }
      } catch (error) {
        console.error('Failed to fetch suggestions:', error)
      }
    }

    const debounceTimer = setTimeout(fetchSuggestions, 300)
    return () => clearTimeout(debounceTimer)
  }, [query])

  // Fetch hot keywords
  useEffect(() => {
    const fetchHotKeywords = async () => {
      try {
        const response = await fetch('/api/v1/search/hot-keywords?period=daily&limit=10')
        const data = await response.json()
        if (data.code === 0) {
          setHotKeywords(data.data || [])
        }
      } catch (error) {
        console.error('Failed to fetch hot keywords:', error)
      }
    }

    fetchHotKeywords()
  }, [])

  // Handle search
  const handleSearch = (searchQuery: string) => {
    if (searchQuery.trim()) {
      navigate(`/search?q=${encodeURIComponent(searchQuery.trim())}`)
    }
  }

  // Handle key events
  const handleKeyDown = (e: React.KeyboardEvent) => {
    if (e.key === 'ArrowDown') {
      e.preventDefault()
      setSelectedIndex(prev => 
        prev < suggestions.length - 1 ? prev + 1 : prev
      )
    } else if (e.key === 'ArrowUp') {
      e.preventDefault()
      setSelectedIndex(prev => prev > 0 ? prev - 1 : -1)
    } else if (e.key === 'Enter') {
      e.preventDefault()
      if (selectedIndex >= 0 && selectedIndex < suggestions.length) {
        handleSearch(suggestions[selectedIndex].text)
      } else {
        handleSearch(query)
      }
    } else if (e.key === 'Escape') {
      setShowSuggestions(false)
    }
  }

  return (
    <div className="min-h-screen flex flex-col items-center justify-center px-4">
      {/* Hero Section */}
      <div className="text-center mb-12 animate-fade-in">
        <div className="inline-flex items-center justify-center w-20 h-20 bg-gradient-to-br from-blue-500 to-purple-600 rounded-2xl mb-6 shadow-lg shadow-blue-500/25">
          <Sparkles className="w-10 h-10 text-white" />
        </div>
        <h1 className="text-5xl font-bold text-white mb-4">
          <span className="text-gradient">SearchX</span>
        </h1>
        <p className="text-xl text-gray-400 max-w-2xl mx-auto">
          企业级分布式全文检索与知识搜索平台
        </p>
      </div>

      {/* Search Box */}
      <div className="w-full max-w-2xl relative animate-slide-up">
        <div className="relative">
          <div className="absolute inset-0 bg-gradient-to-r from-blue-500/20 to-purple-500/20 rounded-2xl blur-xl"></div>
          <div className="relative glass-card p-2">
            <div className="flex items-center">
              <Search className="w-5 h-5 text-gray-400 ml-4" />
              <input
                ref={inputRef}
                type="text"
                value={query}
                onChange={(e) => {
                  setQuery(e.target.value)
                  setShowSuggestions(true)
                  setSelectedIndex(-1)
                }}
                onFocus={() => setShowSuggestions(true)}
                onBlur={() => setTimeout(() => setShowSuggestions(false), 200)}
                onKeyDown={handleKeyDown}
                placeholder="搜索文章、文档、知识库..."
                className="flex-1 bg-transparent border-none outline-none text-white placeholder-gray-400 px-4 py-4 text-lg"
              />
              <button
                onClick={() => handleSearch(query)}
                className="bg-gradient-to-r from-blue-500 to-purple-600 text-white px-6 py-3 rounded-xl font-medium hover:shadow-lg hover:shadow-blue-500/25 transition-all duration-200"
              >
                搜索
              </button>
            </div>
          </div>
        </div>

        {/* Suggestions Dropdown */}
        {showSuggestions && suggestions.length > 0 && (
          <div className="absolute top-full left-0 right-0 mt-2 glass-card overflow-hidden animate-slide-down">
            {suggestions.map((suggestion, index) => (
              <button
                key={suggestion.text}
                onClick={() => handleSearch(suggestion.text)}
                onMouseEnter={() => setSelectedIndex(index)}
                className={cn(
                  'w-full flex items-center px-4 py-3 text-left transition-all duration-150',
                  selectedIndex === index
                    ? 'bg-white/10 text-white'
                    : 'text-gray-300 hover:bg-white/5'
                )}
              >
                <Search className="w-4 h-4 mr-3 text-gray-400" />
                <span className="flex-1">{suggestion.text}</span>
                <ArrowRight className="w-4 h-4 text-gray-400 opacity-0 group-hover:opacity-100" />
              </button>
            ))}
          </div>
        )}
      </div>

      {/* Hot Keywords */}
      {hotKeywords.length > 0 && (
        <div className="w-full max-w-2xl mt-8 animate-slide-up" style={{ animationDelay: '0.2s' }}>
          <div className="flex items-center space-x-2 mb-4">
            <TrendingUp className="w-4 h-4 text-orange-400" />
            <span className="text-sm text-gray-400">热门搜索</span>
          </div>
          <div className="flex flex-wrap gap-2">
            {hotKeywords.map((keyword, index) => (
              <button
                key={keyword.keyword}
                onClick={() => handleSearch(keyword.keyword)}
                className={cn(
                  'px-4 py-2 rounded-full text-sm font-medium transition-all duration-200',
                  index < 3
                    ? 'bg-gradient-to-r from-orange-500/20 to-red-500/20 text-orange-300 border border-orange-500/30 hover:from-orange-500/30 hover:to-red-500/30'
                    : 'bg-white/5 text-gray-300 border border-white/10 hover:bg-white/10'
                )}
              >
                {keyword.keyword}
              </button>
            ))}
          </div>
        </div>
      )}

      {/* Quick Actions */}
      <div className="w-full max-w-2xl mt-12 animate-slide-up" style={{ animationDelay: '0.4s' }}>
        <div className="grid grid-cols-2 md:grid-cols-4 gap-4">
          {[
            { icon: Clock, label: '搜索历史', href: '/history' },
            { icon: Sparkles, label: 'AI 问答', href: '/search?mode=ai' },
            { icon: TrendingUp, label: '热门推荐', href: '/search?sort=hot' },
            { icon: Search, label: '高级搜索', href: '/search?advanced=true' },
          ].map((action) => {
            const Icon = action.icon
            return (
              <button
                key={action.label}
                onClick={() => navigate(action.href)}
                className="glass-card p-4 flex flex-col items-center space-y-2 hover:bg-white/10 transition-all duration-200 group"
              >
                <div className="w-10 h-10 bg-white/5 rounded-lg flex items-center justify-center group-hover:bg-white/10 transition-colors">
                  <Icon className="w-5 h-5 text-gray-400 group-hover:text-white transition-colors" />
                </div>
                <span className="text-sm text-gray-400 group-hover:text-white transition-colors">
                  {action.label}
                </span>
              </button>
            )
          })}
        </div>
      </div>
    </div>
  )
}