package query

import (
	"context"

	"github.com/searchx/searchx/internal/domain/search"
	"github.com/rs/zerolog"
)

// SearchQuery represents a search query request
type SearchQuery struct {
	Query      string            `json:"query" binding:"required"`
	Filters    map[string]string `json:"filters"`
	Sort       string            `json:"sort"`
	Page       int               `json:"page"`
	Size       int               `json:"size"`
	SearchType string            `json:"search_type"`
}

// SuggestQuery represents a suggestion query request
type SuggestQuery struct {
	Prefix string `json:"prefix" binding:"required"`
	Size   int    `json:"size"`
}

// GetSearchHistoryQuery represents a search history query request
type GetSearchHistoryQuery struct {
	UserID int64 `json:"user_id" binding:"required"`
	Page   int   `json:"page"`
	Size   int   `json:"size"`
}

// GetHotKeywordsQuery represents a hot keywords query request
type GetHotKeywordsQuery struct {
	Period string `json:"period"`
	Limit  int    `json:"limit"`
}

// SearchQueryHandler handles search queries
type SearchQueryHandler struct {
	searchRepo    search.SearchRepository
	historyRepo   search.SearchHistoryRepository
	suggestionRepo search.SearchSuggestionRepository
	hotKeywordRepo search.HotKeywordRepository
	log           zerolog.Logger
}

// NewSearchQueryHandler creates a new search query handler
func NewSearchQueryHandler(
	searchRepo search.SearchRepository,
	historyRepo search.SearchHistoryRepository,
	suggestionRepo search.SearchSuggestionRepository,
	hotKeywordRepo search.HotKeywordRepository,
	log zerolog.Logger,
) *SearchQueryHandler {
	return &SearchQueryHandler{
		searchRepo:    searchRepo,
		historyRepo:   historyRepo,
		suggestionRepo: suggestionRepo,
		hotKeywordRepo: hotKeywordRepo,
		log:           log.With().Str("handler", "search_query").Logger(),
	}
}

// HandleSearch handles search query
func (h *SearchQueryHandler) HandleSearch(ctx context.Context, q *SearchQuery) (*search.SearchResult, error) {
	h.log.Info().
		Str("query", q.Query).
		Str("search_type", q.SearchType).
		Int("page", q.Page).
		Int("size", q.Size).
		Msg("Processing search query")

	// Set defaults
	if q.Page <= 0 {
		q.Page = 1
	}
	if q.Size <= 0 {
		q.Size = 20
	}
	if q.Size > 100 {
		q.Size = 100
	}

	// Build search query
	searchQuery := &search.SearchQuery{
		Keywords: parseKeywords(q.Query),
		Filters:  q.Filters,
		Sort:     parseSort(q.Sort),
		Page:     q.Page,
		Size:     q.Size,
	}

	// Execute search
	result, err := h.searchRepo.Search(ctx, "contents", searchQuery)
	if err != nil {
		h.log.Error().Err(err).Str("query", q.Query).Msg("Search failed")
		return nil, err
	}

	return result, nil
}

// HandleSuggest handles suggestion query
func (h *SearchQueryHandler) HandleSuggest(ctx context.Context, q *SuggestQuery) ([]*search.SearchSuggestion, error) {
	h.log.Debug().Str("prefix", q.Prefix).Msg("Getting suggestions")

	if q.Size <= 0 {
		q.Size = 10
	}

	suggestions, err := h.suggestionRepo.GetByKeyword(ctx, q.Prefix, q.Size)
	if err != nil {
		h.log.Error().Err(err).Str("prefix", q.Prefix).Msg("Failed to get suggestions")
		return nil, err
	}

	return suggestions, nil
}

// HandleGetSearchHistory handles search history query
func (h *SearchQueryHandler) HandleGetSearchHistory(ctx context.Context, q *GetSearchHistoryQuery) ([]*search.SearchHistory, int64, error) {
	h.log.Debug().Int64("user_id", q.UserID).Msg("Getting search history")

	if q.Page <= 0 {
		q.Page = 1
	}
	if q.Size <= 0 {
		q.Size = 20
	}

	history, total, err := h.historyRepo.GetByUserID(ctx, q.UserID, q.Page, q.Size)
	if err != nil {
		h.log.Error().Err(err).Int64("user_id", q.UserID).Msg("Failed to get search history")
		return nil, 0, err
	}

	return history, total, nil
}

// HandleGetHotKeywords handles hot keywords query
func (h *SearchQueryHandler) HandleGetHotKeywords(ctx context.Context, q *GetHotKeywordsQuery) ([]*search.HotKeyword, error) {
	h.log.Debug().Str("period", q.Period).Msg("Getting hot keywords")

	if q.Period == "" {
		q.Period = "daily"
	}
	if q.Limit <= 0 {
		q.Limit = 10
	}

	keywords, err := h.hotKeywordRepo.GetByPeriod(ctx, q.Period, q.Limit)
	if err != nil {
		h.log.Error().Err(err).Msg("Failed to get hot keywords")
		return nil, err
	}

	return keywords, nil
}

// parseKeywords parses a query string into keywords
func parseKeywords(query string) []string {
	// Simple keyword parsing - in production, use a proper parser
	keywords := []string{}
	current := ""
	for _, r := range query {
		if r == ' ' {
			if current != "" {
				keywords = append(keywords, current)
				current = ""
			}
		} else {
			current += string(r)
		}
	}
	if current != "" {
		keywords = append(keywords, current)
	}
	return keywords
}

// parseSort parses a sort string into a SortOption
func parseSort(sort string) search.SortOption {
	switch sort {
	case "date":
		return search.SortOption{Field: "published_at", Order: "desc"}
	case "popularity":
		return search.SortOption{Field: "like_count", Order: "desc"}
	case "views":
		return search.SortOption{Field: "view_count", Order: "desc"}
	default:
		return search.SortOption{Field: "_score", Order: "desc"}
	}
}
