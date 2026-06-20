package command

import (
	"context"

	"github.com/searchx/searchx/internal/domain/search"
	"github.com/rs/zerolog"
)

// RecordClickCommand represents a command to record a click
type RecordClickCommand struct {
	SearchHistoryID int64  `json:"search_history_id" binding:"required"`
	ContentID       int64  `json:"content_id" binding:"required"`
	UserID          *int64 `json:"user_id"`
	Position        int    `json:"position"`
}

// ClearSearchHistoryCommand represents a command to clear search history
type ClearSearchHistoryCommand struct {
	UserID int64 `json:"user_id" binding:"required"`
}

// SearchCommandHandler handles search-related commands
type SearchCommandHandler struct {
	searchRepo    search.SearchRepository
	historyRepo   search.SearchHistoryRepository
	clickRepo     search.SearchClickRepository
	suggestionRepo search.SearchSuggestionRepository
	hotKeywordRepo search.HotKeywordRepository
	log           zerolog.Logger
}

// NewSearchCommandHandler creates a new search command handler
func NewSearchCommandHandler(
	searchRepo search.SearchRepository,
	historyRepo search.SearchHistoryRepository,
	clickRepo search.SearchClickRepository,
	suggestionRepo search.SearchSuggestionRepository,
	hotKeywordRepo search.HotKeywordRepository,
	log zerolog.Logger,
) *SearchCommandHandler {
	return &SearchCommandHandler{
		searchRepo:    searchRepo,
		historyRepo:   historyRepo,
		clickRepo:     clickRepo,
		suggestionRepo: suggestionRepo,
		hotKeywordRepo: hotKeywordRepo,
		log:           log.With().Str("handler", "search_command").Logger(),
	}
}

// HandleRecordClick handles click recording
func (h *SearchCommandHandler) HandleRecordClick(ctx context.Context, cmd *RecordClickCommand) error {
	h.log.Debug().
		Int64("search_history_id", cmd.SearchHistoryID).
		Int64("content_id", cmd.ContentID).
		Int("position", cmd.Position).
		Msg("Recording click")

	click := &search.SearchClick{
		SearchHistoryID: cmd.SearchHistoryID,
		ContentID:       cmd.ContentID,
		UserID:          cmd.UserID,
		Position:        cmd.Position,
	}

	return h.clickRepo.Create(ctx, click)
}

// HandleClearSearchHistory handles clearing search history
func (h *SearchCommandHandler) HandleClearSearchHistory(ctx context.Context, cmd *ClearSearchHistoryCommand) error {
	h.log.Info().Int64("user_id", cmd.UserID).Msg("Clearing search history")
	return h.historyRepo.DeleteByUserID(ctx, cmd.UserID)
}