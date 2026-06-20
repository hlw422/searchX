package analytics

import (
	"time"
)

// SearchStats represents search statistics for a period
type SearchStats struct {
	TotalSearches      int64              `json:"total_searches"`
	UniqueUsers        int64              `json:"unique_users"`
	UniqueQueries      int64              `json:"unique_queries"`
	AvgResultsPerQuery float64            `json:"avg_results_per_query"`
	AvgClickPosition   float64            `json:"avg_click_position"`
	ClickThroughRate   float64            `json:"click_through_rate"`
	NoResultRate       float64            `json:"no_result_rate"`
	TimeSeries         []TimeSeriesData   `json:"time_series"`
}

// TimeSeriesData represents a data point in a time series
type TimeSeriesData struct {
	Timestamp time.Time `json:"timestamp"`
	Value     int64     `json:"value"`
}

// KeywordStat represents keyword statistics
type KeywordStat struct {
	Keyword     string  `json:"keyword"`
	SearchCount int64   `json:"search_count"`
	TrendScore  float64 `json:"trend_score"`
	ClickRate   float64 `json:"click_rate"`
	AvgPosition float64 `json:"avg_position"`
}

// NoResultQuery represents a search query that returned no results
type NoResultQuery struct {
	Query          string     `json:"query"`
	Count          int64      `json:"count"`
	LastSearchedAt *time.Time `json:"last_searched_at"`
}

// HeatmapData represents click heatmap data for a position
type HeatmapData struct {
	Position   int     `json:"position"`
	ClickCount int64   `json:"click_count"`
	ClickRate  float64 `json:"click_rate"`
}

// FunnelStep represents a step in a conversion funnel
type FunnelStep struct {
	Step  string  `json:"step"`
	Count int64   `json:"count"`
	Rate  float64 `json:"rate"`
}

// ConversionRate represents search conversion metrics
type ConversionRate struct {
	Rate         float64      `json:"rate"`
	TotalSearch  int64        `json:"total_search"`
	TotalClick   int64        `json:"total_click"`
	TotalAction  int64        `json:"total_action"`
	Funnel       []FunnelStep `json:"funnel"`
}

// ContentStats represents content statistics
type ContentStats struct {
	TotalContents     int64            `json:"total_contents"`
	PublishedContents int64            `json:"published_contents"`
	DraftContents     int64            `json:"draft_contents"`
	TotalViews        int64            `json:"total_views"`
	TotalLikes        int64            `json:"total_likes"`
	TotalComments     int64            `json:"total_comments"`
	TimeSeries        []TimeSeriesData `json:"time_series"`
}

// UserStats represents user statistics
type UserStats struct {
	TotalUsers        int64            `json:"total_users"`
	ActiveUsers       int64            `json:"active_users"`
	NewUsers          int64            `json:"new_users"`
	AvgSessionDur     float64          `json:"avg_session_duration"`
	TimeSeries        []TimeSeriesData `json:"time_series"`
}

// DashboardData represents dashboard overview data
type DashboardData struct {
	SearchStats   SearchStatsSummary `json:"search_stats"`
	ContentStats  ContentStatsSummary `json:"content_stats"`
	UserStats     UserStatsSummary    `json:"user_stats"`
	TopKeywords   []KeywordStat       `json:"top_keywords"`
	TopContents   []TopContent        `json:"top_contents"`
}

// SearchStatsSummary is a summary of search stats
type SearchStatsSummary struct {
	TotalSearches    int64   `json:"total_searches"`
	UniqueQueries    int64   `json:"unique_queries"`
	ClickThroughRate float64 `json:"click_through_rate"`
}

// ContentStatsSummary is a summary of content stats
type ContentStatsSummary struct {
	TotalContents int64 `json:"total_contents"`
	NewContents   int64 `json:"new_contents"`
	TotalViews    int64 `json:"total_views"`
}

// UserStatsSummary is a summary of user stats
type UserStatsSummary struct {
	TotalUsers  int64 `json:"total_users"`
	ActiveUsers int64 `json:"active_users"`
	NewUsers    int64 `json:"new_users"`
}

// TopContent represents a top performing content
type TopContent struct {
	ContentID  int64   `json:"content_id"`
	Title      string  `json:"title"`
	ViewCount  int64   `json:"view_count"`
	LikeCount  int64   `json:"like_count"`
	Score      float64 `json:"score"`
}

// AnalyticsEvent represents a generic analytics event
type AnalyticsEvent struct {
	ID         int64             `json:"id"`
	EventType  string            `json:"event_type"`
	UserID     *int64            `json:"user_id,omitempty"`
	SessionID  string            `json:"session_id"`
	Source     string            `json:"source"`
	Properties map[string]string `json:"properties"`
	CreatedAt  time.Time         `json:"created_at"`
}

// Event type constants
const (
	EventSearch      = "search"
	EventClick       = "click"
	EventView        = "view"
	EventLike        = "like"
	EventFavorite    = "favorite"
	EventShare       = "share"
	EventRegister    = "register"
	EventLogin       = "login"
	EventUpload      = "upload"
	EventCrawl       = "crawl"
)

// Granularity constants
const (
	GranularityHour  = "hour"
	GranularityDay   = "day"
	GranularityWeek  = "week"
	GranularityMonth = "month"
)

// Period constants
const (
	PeriodHourly  = "hourly"
	PeriodDaily   = "daily"
	PeriodWeekly  = "weekly"
	PeriodMonthly = "monthly"
)