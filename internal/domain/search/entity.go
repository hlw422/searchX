package search

import (
	"time"
)

// SearchQuery represents a parsed search query
type SearchQuery struct {
	Keywords    []string          `json:"keywords"`
	ExactPhrases []string          `json:"exact_phrases"`
	ExcludeWords []string          `json:"exclude_words"`
	Filters     map[string]string `json:"filters"`
	DateRange   *DateRange        `json:"date_range,omitempty"`
	Sort        SortOption        `json:"sort"`
	Page        int               `json:"page"`
	Size        int               `json:"size"`
}

type DateRange struct {
	From *time.Time `json:"from,omitempty"`
	To   *time.Time `json:"to,omitempty"`
}

type SortOption struct {
	Field string `json:"field"`
	Order string `json:"order"` // asc, desc
}

// SearchResult represents search results
type SearchResult struct {
	Items      []SearchResultItem `json:"items"`
	Total      int64              `json:"total"`
	Page       int                `json:"page"`
	Size       int                `json:"size"`
	Took       int64              `json:"took"` // milliseconds
	Query      string             `json:"query"`
	Suggestions []string           `json:"suggestions,omitempty"`
	Aggregations map[string]interface{} `json:"aggregations,omitempty"`
}

type SearchResultItem struct {
	ID          string                 `json:"id"`
	UUID        string                 `json:"uuid"`
	Title       string                 `json:"title"`
	Summary     string                 `json:"summary"`
	ContentType string                 `json:"content_type"`
	Author      Author                 `json:"author"`
	Category    *Category              `json:"category,omitempty"`
	Tags        []string               `json:"tags"`
	SourceURL   string                 `json:"source_url,omitempty"`
	Image       string                 `json:"image,omitempty"`
	ViewCount   int64                  `json:"view_count"`
	LikeCount   int64                  `json:"like_count"`
	Score       float64                `json:"score"`
	Highlights  map[string][]string    `json:"highlights,omitempty"`
	PublishedAt *time.Time             `json:"published_at,omitempty"`
	Metadata    map[string]interface{} `json:"metadata,omitempty"`
}

type Author struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Avatar   string `json:"avatar,omitempty"`
}

type Category struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Path string `json:"path,omitempty"`
}

// SearchHistory represents a search history record
type SearchHistory struct {
	ID          int64     `json:"id"`
	UserID      *int64    `json:"user_id,omitempty"`
	SessionID   string    `json:"session_id"`
	Query       string    `json:"query"`
	Filters     string    `json:"filters"`
	ResultCount int       `json:"result_count"`
	ClickCount  int       `json:"click_count"`
	SearchType  string    `json:"search_type"`
	Source      string    `json:"source"`
	IPAddress   string    `json:"ip_address"`
	Duration    int       `json:"duration"`
	CreatedAt   time.Time `json:"created_at"`
}

// SearchSuggestion represents a search suggestion
type SearchSuggestion struct {
	Text  string  `json:"text"`
	Score float64 `json:"score"`
}

// HotKeyword represents a hot search keyword
type HotKeyword struct {
	Keyword     string  `json:"keyword"`
	SearchCount int64   `json:"search_count"`
	TrendScore  float64 `json:"trend_score"`
	Rank        int     `json:"rank"`
}

// SearchClick represents a click on search result
type SearchClick struct {
	ID             int64     `json:"id"`
	SearchHistoryID int64    `json:"search_history_id"`
	ContentID      int64     `json:"content_id"`
	UserID         *int64    `json:"user_id,omitempty"`
	Position       int       `json:"position"`
	CreatedAt      time.Time `json:"created_at"`
}