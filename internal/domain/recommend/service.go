package recommend

import (
	"context"
	"fmt"
	"math"
	"sort"
	"time"

	"github.com/rs/zerolog"
)

// RecommendationService defines the interface for recommendation operations
type RecommendationService interface {
	// GetHotContents returns hot/trending contents
	GetHotContents(ctx context.Context, req *RecommendationRequest) (*RecommendationResult, error)

	// GetPersonalizedContents returns personalized recommendations
	GetPersonalizedContents(ctx context.Context, req *RecommendationRequest) (*RecommendationResult, error)

	// GetRelatedContents returns related/similar contents
	GetRelatedContents(ctx context.Context, contentID int64, strategy string, limit int) (*RecommendationResult, error)

	// GetSimilarUsers returns similar users for collaborative filtering
	GetSimilarUsers(ctx context.Context, userID int64, limit int) ([]SimilarUser, error)

	// RecordInteraction records a user interaction
	RecordInteraction(ctx context.Context, interaction *UserInteraction) error

	// TrainModel triggers recommendation model training
	TrainModel(ctx context.Context, modelType string, dataFrom, dataTo string) (string, error)
}

// recommendationService implements RecommendationService
type recommendationService struct {
	repo         RecommendationRepository
	hotRepo      HotContentRepository
	preferenceRepo UserPreferenceRepository
	vectorRepo   ContentVectorRepository
	log          zerolog.Logger
}

// NewRecommendationService creates a new recommendation service
func NewRecommendationService(
	repo RecommendationRepository,
	hotRepo HotContentRepository,
	preferenceRepo UserPreferenceRepository,
	vectorRepo ContentVectorRepository,
	log zerolog.Logger,
) RecommendationService {
	return &recommendationService{
		repo:         repo,
		hotRepo:      hotRepo,
		preferenceRepo: preferenceRepo,
		vectorRepo:   vectorRepo,
		log:          log.With().Str("service", "recommendation").Logger(),
	}
}

// GetHotContents returns hot/trending contents using a weighted scoring algorithm
func (s *recommendationService) GetHotContents(ctx context.Context, req *RecommendationRequest) (*RecommendationResult, error) {
	start := time.Now()

	// Get hot contents from repository
	hotContents, err := s.hotRepo.GetHotContents(ctx, req.Strategy, req.ContentType, 0, req.Limit)
	if err != nil {
		s.log.Error().Err(err).Msg("Failed to get hot contents")
		return nil, fmt.Errorf("failed to get hot contents: %w", err)
	}

	// Convert to recommended contents
	items := make([]RecommendedContent, 0, len(hotContents))
	for _, hc := range hotContents {
		items = append(items, RecommendedContent{
			ContentID:   hc.ContentID,
			Title:       hc.Title,
			Summary:     hc.Summary,
			ContentType: hc.ContentType,
			Image:       hc.Image,
			AuthorName:  hc.AuthorName,
			Score:       hc.HotScore,
			Reason:      fmt.Sprintf("Hot in %s", hc.Period),
			PublishedAt: hc.PublishedAt,
		})
	}

	// Sort by hot score
	sort.Slice(items, func(i, j int) bool {
		return items[i].Score > items[j].Score
	})

	// Apply limit
	if req.Limit > 0 && len(items) > req.Limit {
		items = items[:req.Limit]
	}

	return &RecommendationResult{
		Items:      items,
		TotalCount: len(items),
		Algorithm:  "hot_articles",
		RequestID:  fmt.Sprintf("hot_%d", time.Now().UnixNano()),
		Took:       time.Since(start).Milliseconds(),
	}, nil
}

// GetPersonalizedContents returns personalized recommendations using collaborative filtering
func (s *recommendationService) GetPersonalizedContents(ctx context.Context, req *RecommendationRequest) (*RecommendationResult, error) {
	start := time.Now()

	// Get user interactions
	interactions, err := s.repo.GetUserInteractions(ctx, req.UserID, "", 100)
	if err != nil {
		s.log.Error().Err(err).Msg("Failed to get user interactions")
		return nil, fmt.Errorf("failed to get user interactions: %w", err)
	}

	// If user has no interactions, fall back to hot contents
	if len(interactions) == 0 {
		s.log.Info().Int64("user_id", req.UserID).Msg("No user interactions found, falling back to hot contents")
		return s.GetHotContents(ctx, req)
	}

	// Get user preferences
	preferences, err := s.preferenceRepo.GetUserPreferences(ctx, req.UserID)
	if err != nil {
		s.log.Error().Err(err).Msg("Failed to get user preferences")
		// Continue with empty preferences
		preferences = make(map[string]float64)
	}

	// Get personalized recommendations from repository
	recommendations, err := s.repo.GetPersonalizedContents(ctx, req.UserID, req.ContentType, req.ExcludeIDs, req.Limit*2)
	if err != nil {
		s.log.Error().Err(err).Msg("Failed to get personalized contents")
		return nil, fmt.Errorf("failed to get personalized contents: %w", err)
	}

	// Apply preference-based re-ranking
	s.rerankByPreferences(recommendations, preferences)

	// Apply limit
	if req.Limit > 0 && len(recommendations) > req.Limit {
		recommendations = recommendations[:req.Limit]
	}

	// Set reason for each recommendation
	for i := range recommendations {
		if recommendations[i].Reason == "" {
			recommendations[i].Reason = "Based on your interests"
		}
	}

	return &RecommendationResult{
		Items:      recommendations,
		TotalCount: len(recommendations),
		Algorithm:  "collaborative_filtering",
		RequestID:  fmt.Sprintf("personalized_%d_%d", req.UserID, time.Now().UnixNano()),
		Took:       time.Since(start).Milliseconds(),
	}, nil
}

// GetRelatedContents returns related/similar contents
func (s *recommendationService) GetRelatedContents(ctx context.Context, contentID int64, strategy string, limit int) (*RecommendationResult, error) {
	start := time.Now()

	// Get related contents from repository
	related, err := s.repo.GetRelatedContents(ctx, contentID, strategy, limit)
	if err != nil {
		s.log.Error().Err(err).Msg("Failed to get related contents")
		return nil, fmt.Errorf("failed to get related contents: %w", err)
	}

	// Set reason based on strategy
	for i := range related {
		switch strategy {
		case "tag":
			related[i].Reason = "Similar tags"
		case "category":
			related[i].Reason = "Same category"
		case "embedding":
			related[i].Reason = "Similar content"
		case "collaborative":
			related[i].Reason = "Users also liked"
		default:
			related[i].Reason = "Related content"
		}
	}

	return &RecommendationResult{
		Items:      related,
		TotalCount: len(related),
		Algorithm:  fmt.Sprintf("related_%s", strategy),
		RequestID:  fmt.Sprintf("related_%d_%s_%d", contentID, strategy, time.Now().UnixNano()),
		Took:       time.Since(start).Milliseconds(),
	}, nil
}

// GetSimilarUsers returns similar users for collaborative filtering
func (s *recommendationService) GetSimilarUsers(ctx context.Context, userID int64, limit int) ([]SimilarUser, error) {
	return s.repo.GetSimilarUsers(ctx, userID, limit)
}

// RecordInteraction records a user interaction
func (s *recommendationService) RecordInteraction(ctx context.Context, interaction *UserInteraction) error {
	if interaction.CreatedAt.IsZero() {
		interaction.CreatedAt = time.Now()
	}

	// Record interaction
	if err := s.repo.RecordInteraction(ctx, interaction); err != nil {
		s.log.Error().Err(err).Msg("Failed to record interaction")
		return fmt.Errorf("failed to record interaction: %w", err)
	}

	// Update user preferences asynchronously
	go func() {
		// Get recent interactions for the user
		interactions, err := s.repo.GetUserInteractions(ctx, interaction.UserID, "", 50)
		if err != nil {
			s.log.Error().Err(err).Msg("Failed to get user interactions for preference update")
			return
		}

		// Update user preferences
		if err := s.preferenceRepo.UpdateUserPreferences(ctx, interaction.UserID, interactions); err != nil {
			s.log.Error().Err(err).Msg("Failed to update user preferences")
		}
	}()

	return nil
}

// TrainModel triggers recommendation model training
func (s *recommendationService) TrainModel(ctx context.Context, modelType string, dataFrom, dataTo string) (string, error) {
	jobID, err := s.repo.TrainModel(ctx, modelType, dataFrom, dataTo)
	if err != nil {
		s.log.Error().Err(err).Msg("Failed to trigger model training")
		return "", fmt.Errorf("failed to trigger model training: %w", err)
	}

	s.log.Info().
		Str("model_type", modelType).
		Str("job_id", jobID).
		Msg("Model training triggered")

	return jobID, nil
}

// rerankByPreferences re-ranks recommendations based on user preferences
func (s *recommendationService) rerankByPreferences(items []RecommendedContent, preferences map[string]float64) {
	if len(preferences) == 0 {
		return
	}

	// Calculate preference-based scores
	for i := range items {
		preferenceScore := 0.0

		// Check content type preference
		if score, ok := preferences[items[i].ContentType]; ok {
			preferenceScore += score
		}

		// Check author preference
		if score, ok := preferences[items[i].AuthorName]; ok {
			preferenceScore += score * 0.5
		}

		// Combine original score with preference score
		items[i].Score = items[i].Score*0.7 + preferenceScore*0.3
	}

	// Re-sort by combined score
	sort.Slice(items, func(i, j int) bool {
		return items[i].Score > items[j].Score
	})
}

// calculateHotScore calculates hot score using a weighted algorithm
func calculateHotScore(pv, uv, clicks int64, publishedAt time.Time, config HotArticlesConfig) float64 {
	// Base score from interactions
	baseScore := float64(pv)*config.WeightPV +
		float64(uv)*config.WeightUV +
		float64(clicks)*config.WeightClick

	// Time decay factor (newer content gets higher score)
	hoursSincePublished := time.Since(publishedAt).Hours()
	timeDecay := math.Exp(-hoursSincePublished / 24.0) // Decay over 24 hours

	// Apply time decay
	finalScore := baseScore * timeDecay * config.WeightTime

	return finalScore
}

// calculateCosineSimilarity calculates cosine similarity between two vectors
func calculateCosineSimilarity(vec1, vec2 []float32) float64 {
	if len(vec1) != len(vec2) || len(vec1) == 0 {
		return 0.0
	}

	var dotProduct, norm1, norm2 float64
	for i := range vec1 {
		dotProduct += float64(vec1[i]) * float64(vec2[i])
		norm1 += float64(vec1[i]) * float64(vec1[i])
		norm2 += float64(vec2[i]) * float64(vec2[i])
	}

	if norm1 == 0 || norm2 == 0 {
		return 0.0
	}

	return dotProduct / (math.Sqrt(norm1) * math.Sqrt(norm2))
}