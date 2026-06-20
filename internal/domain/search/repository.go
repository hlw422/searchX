package search

import (
	"context"
)

// SearchRepository defines the interface for search operations
type SearchRepository interface {
	// Search performs a full-text search
	Search(ctx context.Context, index string, query *SearchQuery) (*SearchResult, error)

	// Suggest returns search suggestions
	Suggest(ctx context.Context, index string, prefix string, size int) ([]SearchSuggestion, error)

	// VectorSearch performs a vector similarity search
	VectorSearch(ctx context.Context, index string, vector []float32, size int) (*SearchResult, error)

	// HybridSearch performs a hybrid search (BM25 + Vector)
	HybridSearch(ctx context.Context, index string, query string, vector []float32, size int) (*SearchResult, error)

	// Index indexes a document
	Index(ctx context.Context, index string, id string, document interface{}) error

	// BulkIndex indexes multiple documents
	BulkIndex(ctx context.Context, index string, documents map[string]interface{}) error

	// Delete removes a document from the index
	Delete(ctx context.Context, index string, id string) error

	// Update updates a document in the index
	Update(ctx context.Context, index string, id string, document interface{}) error

	// Exists checks if a document exists
	Exists(ctx context.Context, index string, id string) (bool, error)

	// Count counts documents matching a query
	Count(ctx context.Context, index string, query interface{}) (int64, error)
}

// SearchHistoryRepository defines the interface for search history operations
type SearchHistoryRepository interface {
	Create(ctx context.Context, history *SearchHistory) error
	GetByUserID(ctx context.Context, userID int64, page, size int) ([]*SearchHistory, int64, error)
	GetBySessionID(ctx context.Context, sessionID string, page, size int) ([]*SearchHistory, int64, error)
	GetPopularQueries(ctx context.Context, limit int) ([]*HotKeyword, error)
	Delete(ctx context.Context, id int64) error
	DeleteByUserID(ctx context.Context, userID int64) error
}

// SearchClickRepository defines the interface for search click operations
type SearchClickRepository interface {
	Create(ctx context.Context, click *SearchClick) error
	GetBySearchHistoryID(ctx context.Context, searchHistoryID int64) ([]*SearchClick, error)
	GetClickStats(ctx context.Context, contentID int64) (int64, error)
}

// SearchSuggestionRepository defines the interface for search suggestion operations
type SearchSuggestionRepository interface {
	Create(ctx context.Context, suggestion *SearchSuggestion) error
	GetByKeyword(ctx context.Context, keyword string, size int) ([]*SearchSuggestion, error)
	UpdateScore(ctx context.Context, keyword, suggestion string, score float64) error
	Delete(ctx context.Context, keyword, suggestion string) error
}

// HotKeywordRepository defines the interface for hot keyword operations
type HotKeywordRepository interface {
	Create(ctx context.Context, keyword *HotKeyword) error
	GetByPeriod(ctx context.Context, period string, limit int) ([]*HotKeyword, error)
	UpdateScore(ctx context.Context, keyword string, score float64) error
	Delete(ctx context.Context, keyword string) error
}