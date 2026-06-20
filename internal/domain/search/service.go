package search

import (
	"context"
	"time"

	"github.com/searchx/searchx/pkg/errors"
	"github.com/searchx/searchx/pkg/logger"
)

// Service defines the search domain service
type Service interface {
	// Search performs a search operation
	Search(ctx context.Context, req *SearchRequest) (*SearchResult, error)

	// Suggest returns search suggestions
	Suggest(ctx context.Context, prefix string, size int) ([]SearchSuggestion, error)

	// RecordClick records a click on search result
	RecordClick(ctx context.Context, req *ClickRequest) error

	// GetSearchHistory returns search history for a user
	GetSearchHistory(ctx context.Context, userID int64, page, size int) ([]*SearchHistory, int64, error)

	// GetHotKeywords returns hot search keywords
	GetHotKeywords(ctx context.Context, period string, limit int) ([]*HotKeyword, error)

	// ClearSearchHistory clears search history for a user
	ClearSearchHistory(ctx context.Context, userID int64) error
}

type SearchRequest struct {
	Query      string            `json:"query" binding:"required"`
	Filters    map[string]string `json:"filters,omitempty"`
	Sort       string            `json:"sort,omitempty"` // relevance, hot, time
	Page       int               `json:"page,omitempty"`
	Size       int               `json:"size,omitempty"`
	UserID     int64             `json:"user_id,omitempty"`
	SessionID  string            `json:"session_id,omitempty"`
	Source     string            `json:"source,omitempty"`
	IPAddress  string            `json:"ip_address,omitempty"`
	SearchType string            `json:"search_type,omitempty"` // fulltext, vector, hybrid
}

type ClickRequest struct {
	SearchHistoryID int64 `json:"search_history_id" binding:"required"`
	ContentID       int64 `json:"content_id" binding:"required"`
	UserID          int64 `json:"user_id,omitempty"`
	Position        int   `json:"position"`
}

type service struct {
	searchRepo    SearchRepository
	historyRepo   SearchHistoryRepository
	clickRepo     SearchClickRepository
	suggestionRepo SearchSuggestionRepository
	hotKeywordRepo HotKeywordRepository
}

// NewService creates a new search service
func NewService(
	searchRepo SearchRepository,
	historyRepo SearchHistoryRepository,
	clickRepo SearchClickRepository,
	suggestionRepo SearchSuggestionRepository,
	hotKeywordRepo HotKeywordRepository,
) Service {
	return &service{
		searchRepo:    searchRepo,
		historyRepo:   historyRepo,
		clickRepo:     clickRepo,
		suggestionRepo: suggestionRepo,
		hotKeywordRepo: hotKeywordRepo,
	}
}

func (s *service) Search(ctx context.Context, req *SearchRequest) (*SearchResult, error) {
	start := time.Now()

	// Build search query
	query := &SearchQuery{
		Keywords: parseKeywords(req.Query),
		Filters:  req.Filters,
		Page:     req.Page,
		Size:     req.Size,
		Sort:     parseSort(req.Sort),
	}

	if query.Page <= 0 {
		query.Page = 1
	}
	if query.Size <= 0 {
		query.Size = 10
	}
	if query.Size > 100 {
		query.Size = 100
	}

	// Perform search
	index := determineIndex(req.SearchType)
	result, err := s.searchRepo.Search(ctx, index, query)
	if err != nil {
		logger.Error().Err(err).Str("query", req.Query).Msg("search failed")
		return nil, errors.Wrap(err, errors.ErrSearchFailed.Code, "search failed")
	}

	// Calculate duration
	duration := time.Since(start).Milliseconds()

	// Record search history
	if req.UserID > 0 || req.SessionID != "" {
		history := &SearchHistory{
			UserID:      &req.UserID,
			SessionID:   req.SessionID,
			Query:       req.Query,
			ResultCount: int(result.Total),
			SearchType:  req.SearchType,
			Source:      req.Source,
			IPAddress:   req.IPAddress,
			Duration:    int(duration),
		}
		if err := s.historyRepo.Create(ctx, history); err != nil {
			logger.Error().Err(err).Msg("failed to record search history")
		}
	}

	result.Took = duration
	return result, nil
}

func (s *service) Suggest(ctx context.Context, prefix string, size int) ([]SearchSuggestion, error) {
	if size <= 0 {
		size = 10
	}
	if size > 20 {
		size = 20
	}

	suggestions, err := s.searchRepo.Suggest(ctx, "article_index", prefix, size)
	if err != nil {
		logger.Error().Err(err).Str("prefix", prefix).Msg("suggest failed")
		return nil, errors.Wrap(err, errors.ErrSearchFailed.Code, "suggest failed")
	}

	return suggestions, nil
}

func (s *service) RecordClick(ctx context.Context, req *ClickRequest) error {
	click := &SearchClick{
		SearchHistoryID: req.SearchHistoryID,
		ContentID:       req.ContentID,
		UserID:          &req.UserID,
		Position:        req.Position,
	}

	if err := s.clickRepo.Create(ctx, click); err != nil {
		logger.Error().Err(err).Msg("failed to record click")
		return errors.Wrap(err, errors.ErrInternal.Code, "failed to record click")
	}

	return nil
}

func (s *service) GetSearchHistory(ctx context.Context, userID int64, page, size int) ([]*SearchHistory, int64, error) {
	if page <= 0 {
		page = 1
	}
	if size <= 0 {
		size = 10
	}

	histories, total, err := s.historyRepo.GetByUserID(ctx, userID, page, size)
	if err != nil {
		logger.Error().Err(err).Int64("userID", userID).Msg("failed to get search history")
		return nil, 0, errors.Wrap(err, errors.ErrInternal.Code, "failed to get search history")
	}

	return histories, total, nil
}

func (s *service) GetHotKeywords(ctx context.Context, period string, limit int) ([]*HotKeyword, error) {
	if limit <= 0 {
		limit = 10
	}
	if limit > 100 {
		limit = 100
	}

	keywords, err := s.hotKeywordRepo.GetByPeriod(ctx, period, limit)
	if err != nil {
		logger.Error().Err(err).Str("period", period).Msg("failed to get hot keywords")
		return nil, errors.Wrap(err, errors.ErrInternal.Code, "failed to get hot keywords")
	}

	return keywords, nil
}

func (s *service) ClearSearchHistory(ctx context.Context, userID int64) error {
	if err := s.historyRepo.DeleteByUserID(ctx, userID); err != nil {
		logger.Error().Err(err).Int64("userID", userID).Msg("failed to clear search history")
		return errors.Wrap(err, errors.ErrInternal.Code, "failed to clear search history")
	}

	return nil
}

// Helper functions

func parseKeywords(query string) []string {
	// Simple keyword parsing - split by space
	// In production, use the Query Parser (Lexer -> Parser -> AST -> QueryBuilder)
	keywords := []string{}
	if query != "" {
		keywords = append(keywords, query)
	}
	return keywords
}

func parseSort(sort string) SortOption {
	switch sort {
	case "hot":
		return SortOption{Field: "hot_score", Order: "desc"}
	case "time":
		return SortOption{Field: "published_at", Order: "desc"}
	default:
		return SortOption{Field: "_score", Order: "desc"}
	}
}

func determineIndex(searchType string) string {
	switch searchType {
	case "document":
		return "document_index"
	default:
		return "article_index"
	}
}