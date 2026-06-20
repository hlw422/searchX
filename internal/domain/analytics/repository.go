package analytics

import (
	"context"
	"time"
)

// AnalyticsRepository defines the interface for analytics data operations
type AnalyticsRepository interface {
	// RecordEvent records an analytics event
	RecordEvent(ctx context.Context, event *AnalyticsEvent) error

	// GetSearchStats returns search statistics for a date range
	GetSearchStats(ctx context.Context, startDate, endDate time.Time, granularity string) (*SearchStats, error)

	// GetTopKeywords returns top search keywords
	GetTopKeywords(ctx context.Context, startDate, endDate time.Time, limit int) ([]KeywordStat, error)

	// GetNoResultQueries returns searches with no results
	GetNoResultQueries(ctx context.Context, startDate, endDate time.Time, limit int) ([]NoResultQuery, error)

	// GetClickHeatmap returns click position heatmap data
	GetClickHeatmap(ctx context.Context, startDate, endDate time.Time, contentID *int64) ([]HeatmapData, error)

	// GetConversionRate returns search-to-click conversion rate
	GetConversionRate(ctx context.Context, startDate, endDate time.Time, funnelType string) (*ConversionRate, error)

	// GetContentStats returns content statistics
	GetContentStats(ctx context.Context, startDate, endDate time.Time) (*ContentStats, error)

	// GetUserStats returns user statistics
	GetUserStats(ctx context.Context, startDate, endDate time.Time) (*UserStats, error)

	// GetDashboardData returns dashboard overview data
	GetDashboardData(ctx context.Context, period string) (*DashboardData, error)
}

// SearchAnalyticsRepository defines the interface for search-specific analytics
type SearchAnalyticsRepository interface {
	// RecordSearch records a search event
	RecordSearch(ctx context.Context, query string, userID *int64, sessionID string, resultCount int, duration int) error

	// RecordClick records a click on a search result
	RecordClick(ctx context.Context, searchHistoryID, contentID int64, userID *int64, position int) error

	// GetSearchVolume returns search volume over time
	GetSearchVolume(ctx context.Context, startDate, endDate time.Time, granularity string) ([]TimeSeriesData, error)

	// GetTopQueries returns the most popular search queries
	GetTopQueries(ctx context.Context, startDate, endDate time.Time, limit int) ([]KeywordStat, error)

	// GetZeroResultQueries returns queries that returned no results
	GetZeroResultQueries(ctx context.Context, startDate, endDate time.Time, limit int) ([]NoResultQuery, error)
}

// ContentAnalyticsRepository defines the interface for content-specific analytics
type ContentAnalyticsRepository interface {
	// RecordView records a content view
	RecordView(ctx context.Context, contentID int64, userID *int64, sessionID string, duration int) error

	// GetContentViews returns view count for a content
	GetContentViews(ctx context.Context, contentID int64, startDate, endDate time.Time) (int64, error)

	// GetPopularContents returns most viewed contents
	GetPopularContents(ctx context.Context, startDate, endDate time.Time, limit int) ([]TopContent, error)

	// GetContentEngagement returns engagement metrics for contents
	GetContentEngagement(ctx context.Context, startDate, endDate time.Time) (map[string]int64, error)
}