package analytics

import (
	"context"
	"time"

	"github.com/rs/zerolog"
)

// Service defines the analytics domain service
type Service struct {
	repo AnalyticsRepository
	log  zerolog.Logger
}

// NewService creates a new analytics service
func NewService(repo AnalyticsRepository, log zerolog.Logger) *Service {
	return &Service{
		repo: repo,
		log:  log.With().Str("service", "analytics").Logger(),
	}
}

// RecordEvent records an analytics event
func (s *Service) RecordEvent(ctx context.Context, event *AnalyticsEvent) error {
	s.log.Debug().
		Str("event_type", event.EventType).
		Str("session_id", event.SessionID).
		Msg("Recording analytics event")

	return s.repo.RecordEvent(ctx, event)
}

// GetSearchStats returns search statistics
func (s *Service) GetSearchStats(ctx context.Context, startDate, endDate time.Time, granularity string) (*SearchStats, error) {
	s.log.Info().
		Time("start_date", startDate).
		Time("end_date", endDate).
		Str("granularity", granularity).
		Msg("Getting search stats")

	return s.repo.GetSearchStats(ctx, startDate, endDate, granularity)
}

// GetTopKeywords returns top search keywords
func (s *Service) GetTopKeywords(ctx context.Context, startDate, endDate time.Time, limit int) ([]KeywordStat, error) {
	if limit <= 0 {
		limit = 10
	}
	return s.repo.GetTopKeywords(ctx, startDate, endDate, limit)
}

// GetNoResultQueries returns queries with no results
func (s *Service) GetNoResultQueries(ctx context.Context, startDate, endDate time.Time, limit int) ([]NoResultQuery, error) {
	if limit <= 0 {
		limit = 50
	}
	return s.repo.GetNoResultQueries(ctx, startDate, endDate, limit)
}

// GetClickHeatmap returns click heatmap data
func (s *Service) GetClickHeatmap(ctx context.Context, startDate, endDate time.Time, contentID *int64) ([]HeatmapData, error) {
	return s.repo.GetClickHeatmap(ctx, startDate, endDate, contentID)
}

// GetConversionRate returns search conversion rate
func (s *Service) GetConversionRate(ctx context.Context, startDate, endDate time.Time, funnelType string) (*ConversionRate, error) {
	if funnelType == "" {
		funnelType = "search_to_click"
	}
	return s.repo.GetConversionRate(ctx, startDate, endDate, funnelType)
}

// GetContentStats returns content statistics
func (s *Service) GetContentStats(ctx context.Context, startDate, endDate time.Time) (*ContentStats, error) {
	return s.repo.GetContentStats(ctx, startDate, endDate)
}

// GetUserStats returns user statistics
func (s *Service) GetUserStats(ctx context.Context, startDate, endDate time.Time) (*UserStats, error) {
	return s.repo.GetUserStats(ctx, startDate, endDate)
}

// GetDashboardData returns dashboard overview data
func (s *Service) GetDashboardData(ctx context.Context, period string) (*DashboardData, error) {
	if period == "" {
		period = "today"
	}
	return s.repo.GetDashboardData(ctx, period)
}