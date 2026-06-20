package recommend

import (
	"time"
)

// RecommendedContent represents a recommended content item
type RecommendedContent struct {
	ContentID   int64     `json:"content_id"`
	Title       string    `json:"title"`
	Summary     string    `json:"summary"`
	ContentType string    `json:"content_type"`
	Image       string    `json:"image"`
	AuthorName  string    `json:"author_name"`
	Score       float64   `json:"score"`
	Reason      string    `json:"reason"`
	PublishedAt time.Time `json:"published_at"`
}

// SimilarUser represents a similar user for collaborative filtering
type SimilarUser struct {
	UserID     int64   `json:"user_id"`
	Nickname   string  `json:"nickname"`
	Avatar     string  `json:"avatar"`
	Similarity float64 `json:"similarity"`
}

// UserInteraction represents a user interaction with content
type UserInteraction struct {
	ID              int64             `json:"id"`
	UserID          int64             `json:"user_id"`
	ContentID       int64             `json:"content_id"`
	InteractionType string            `json:"interaction_type"` // view, click, like, favorite, share
	Duration        int               `json:"duration"`
	Metadata        map[string]string `json:"metadata,omitempty"`
	CreatedAt       time.Time         `json:"created_at"`
}

// ContentSimilarity represents similarity between two contents
type ContentSimilarity struct {
	ContentID1 int64   `json:"content_id_1"`
	ContentID2 int64   `json:"content_id_2"`
	Similarity float64 `json:"similarity"`
	SimType    string  `json:"sim_type"` // tag, category, embedding, collaborative
}

// RecommendationModel represents a trained recommendation model
type RecommendationModel struct {
	ID          int64     `json:"id"`
	ModelType   string    `json:"model_type"` // collaborative, content-based, hybrid
	Version     string    `json:"version"`
	Status      string    `json:"status"` // training, ready, failed
	TrainedAt   time.Time `json:"trained_at"`
	DataFrom    time.Time `json:"data_from"`
	DataTo      time.Time `json:"data_to"`
	Metrics     map[string]float64 `json:"metrics,omitempty"`
	FilePath    string    `json:"file_path"`
}

// HotContent represents a hot/trending content item with scoring components
type HotContent struct {
	ContentID   int64   `json:"content_id"`
	Title       string  `json:"title"`
	Summary     string  `json:"summary"`
	ContentType string  `json:"content_type"`
	Image       string  `json:"image"`
	AuthorName  string  `json:"author_name"`
	PVCount     int64   `json:"pv_count"`
	UVCount     int64   `json:"uv_count"`
	ClickCount  int64   `json:"click_count"`
	HotScore    float64 `json:"hot_score"`
	Period      string  `json:"period"` // hourly, daily, weekly, monthly
	PublishedAt time.Time `json:"published_at"`
}

// RecommendationRequest represents a request for recommendations
type RecommendationRequest struct {
	UserID      int64   `json:"user_id"`
	ContentType string  `json:"content_type,omitempty"`
	Limit       int     `json:"limit"`
	ExcludeIDs  []int64 `json:"exclude_ids,omitempty"`
	Strategy    string  `json:"strategy,omitempty"`
}

// RecommendationResult represents the result of a recommendation request
type RecommendationResult struct {
	Items      []RecommendedContent `json:"items"`
	TotalCount int                  `json:"total_count"`
	Algorithm  string               `json:"algorithm"`
	RequestID  string               `json:"request_id"`
	Took       int64                `json:"took"` // milliseconds
}