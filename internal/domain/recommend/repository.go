package recommend

import (
	"context"
)

// RecommendationRepository defines the interface for recommendation operations
type RecommendationRepository interface {
	// GetHotContents returns hot/trending contents
	GetHotContents(ctx context.Context, period string, contentType string, categoryID int64, limit int) ([]RecommendedContent, error)

	// GetPersonalizedContents returns personalized recommendations for a user
	GetPersonalizedContents(ctx context.Context, userID int64, contentType string, excludeIDs []int64, limit int) ([]RecommendedContent, error)

	// GetRelatedContents returns related/similar contents
	GetRelatedContents(ctx context.Context, contentID int64, strategy string, limit int) ([]RecommendedContent, error)

	// GetSimilarUsers returns similar users for collaborative filtering
	GetSimilarUsers(ctx context.Context, userID int64, limit int) ([]SimilarUser, error)

	// RecordInteraction records a user interaction
	RecordInteraction(ctx context.Context, interaction *UserInteraction) error

	// GetUserInteractions returns interactions for a user
	GetUserInteractions(ctx context.Context, userID int64, interactionType string, limit int) ([]UserInteraction, error)

	// GetContentInteractions returns interactions for a content item
	GetContentInteractions(ctx context.Context, contentID int64, interactionType string, limit int) ([]UserInteraction, error)

	// TrainModel triggers recommendation model training
	TrainModel(ctx context.Context, modelType string, dataFrom, dataTo string) (string, error)

	// GetModelStatus returns the status of a recommendation model
	GetModelStatus(ctx context.Context, jobID string) (*RecommendationModel, error)

	// UpdateContentSimilarity updates similarity scores between contents
	UpdateContentSimilarity(ctx context.Context, similarity *ContentSimilarity) error

	// GetContentSimilarities returns similarities for a content item
	GetContentSimilarities(ctx context.Context, contentID int64, simType string, limit int) ([]ContentSimilarity, error)
}

// HotContentRepository defines the interface for hot content operations
type HotContentRepository interface {
	// GetHotContents returns hot contents for a period
	GetHotContents(ctx context.Context, period string, contentType string, categoryID int64, limit int) ([]HotContent, error)

	// UpdateHotScore updates the hot score for a content item
	UpdateHotScore(ctx context.Context, contentID int64, score float64, period string) error

	// CalculateHotScores calculates hot scores based on interaction data
	CalculateHotScores(ctx context.Context, period string, config HotArticlesConfig) error

	// GetTopContents returns top contents by hot score
	GetTopContents(ctx context.Context, period string, limit int) ([]HotContent, error)
}

// UserPreferenceRepository defines the interface for user preference operations
type UserPreferenceRepository interface {
	// GetUserPreferences returns user preferences for recommendation
	GetUserPreferences(ctx context.Context, userID int64) (map[string]float64, error)

	// UpdateUserPreferences updates user preferences based on interactions
	UpdateUserPreferences(ctx context.Context, userID int64, interactions []UserInteraction) error

	// GetUserTags returns tags associated with a user
	GetUserTags(ctx context.Context, userID int64) ([]string, error)

	// GetUserCategories returns categories associated with a user
	GetUserCategories(ctx context.Context, userID int64) ([]int64, error)
}

// ContentVectorRepository defines the interface for content vector operations
type ContentVectorRepository interface {
	// GetContentVector returns the vector representation of a content item
	GetContentVector(ctx context.Context, contentID int64) ([]float32, error)

	// UpdateContentVector updates the vector representation of a content item
	UpdateContentVector(ctx context.Context, contentID int64, vector []float32) error

	// FindSimilarByVector finds similar contents by vector similarity
	FindSimilarByVector(ctx context.Context, vector []float32, limit int) ([]int64, error)

	// BatchUpdateVectors updates vectors for multiple content items
	BatchUpdateVectors(ctx context.Context, vectors map[int64][]float32) error
}

// HotArticlesConfig represents configuration for hot articles calculation
type HotArticlesConfig struct {
	WeightPV    float64 `json:"weight_pv"`
	WeightUV    float64 `json:"weight_uv"`
	WeightClick float64 `json:"weight_click"`
	WeightTime  float64 `json:"weight_time"`
}