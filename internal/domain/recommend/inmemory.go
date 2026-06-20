package recommend

import (
	"context"
	"fmt"
	"math"
	"math/rand"
	"sort"
	"sync"
	"time"
)

// InMemoryRecommendationRepository is an in-memory implementation for development/testing
type InMemoryRecommendationRepository struct {
	hotRepo      HotContentRepository
	interactions []UserInteraction
	similarities []ContentSimilarity
	mu           sync.RWMutex
}

// NewInMemoryRecommendationRepository creates a new in-memory recommendation repository
func NewInMemoryRecommendationRepository(hotRepo HotContentRepository) RecommendationRepository {
	return &InMemoryRecommendationRepository{
		hotRepo:      hotRepo,
		interactions: make([]UserInteraction, 0),
		similarities: make([]ContentSimilarity, 0),
	}
}

func (r *InMemoryRecommendationRepository) GetHotContents(ctx context.Context, period string, contentType string, categoryID int64, limit int) ([]RecommendedContent, error) {
	hotContents, err := r.hotRepo.GetHotContents(ctx, period, contentType, categoryID, limit)
	if err != nil {
		return nil, err
	}

	result := make([]RecommendedContent, len(hotContents))
	for i, hc := range hotContents {
		result[i] = RecommendedContent{
			ContentID:   hc.ContentID,
			Title:       hc.Title,
			Summary:     hc.Summary,
			ContentType: hc.ContentType,
			Image:       hc.Image,
			AuthorName:  hc.AuthorName,
			Score:       hc.HotScore,
			Reason:      fmt.Sprintf("Trending %s", period),
			PublishedAt: hc.PublishedAt,
		}
	}
	return result, nil
}

func (r *InMemoryRecommendationRepository) GetPersonalizedContents(ctx context.Context, userID int64, contentType string, excludeIDs []int64, limit int) ([]RecommendedContent, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	// Get user interactions to build preferences
	userInteractions := make([]UserInteraction, 0)
	for _, i := range r.interactions {
		if i.UserID == userID {
			userInteractions = append(userInteractions, i)
		}
	}

	// If no interactions, return empty (caller will fall back to hot)
	if len(userInteractions) == 0 {
		return nil, nil
	}

	// Build content interaction map
	contentScores := make(map[int64]float64)
	for _, interaction := range userInteractions {
		switch interaction.InteractionType {
		case "view":
			contentScores[interaction.ContentID] += 1.0
		case "click":
			contentScores[interaction.ContentID] += 2.0
		case "like":
			contentScores[interaction.ContentID] += 3.0
		case "favorite":
			contentScores[interaction.ContentID] += 4.0
		case "share":
			contentScores[interaction.ContentID] += 5.0
		}
	}

	// Sort by score
	type contentScore struct {
		contentID int64
		score     float64
	}
	sorted := make([]contentScore, 0, len(contentScores))
	for id, score := range contentScores {
		sorted = append(sorted, contentScore{id, score})
	}
	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i].score > sorted[j].score
	})

	// Generate recommendations (simulated)
	result := make([]RecommendedContent, 0, limit)
	for _, cs := range sorted {
		if len(result) >= limit {
			break
		}
		result = append(result, RecommendedContent{
			ContentID:   cs.contentID,
			Title:       fmt.Sprintf("Recommended Content %d", cs.contentID),
			Summary:     "Based on your interests",
			ContentType: "article",
			Score:       cs.score / 10.0,
			Reason:      "Based on your interests",
			PublishedAt: time.Now().Add(-time.Duration(rand.Intn(72)) * time.Hour),
		})
	}

	return result, nil
}

func (r *InMemoryRecommendationRepository) GetRelatedContents(ctx context.Context, contentID int64, strategy string, limit int) ([]RecommendedContent, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	// Find similarities for the content
	related := make([]RecommendedContent, 0, limit)
	for _, sim := range r.similarities {
		if len(related) >= limit {
			break
		}
		if sim.ContentID1 == contentID && sim.SimType == strategy {
			related = append(related, RecommendedContent{
				ContentID:   sim.ContentID2,
				Title:       fmt.Sprintf("Related Content %d", sim.ContentID2),
				Summary:     fmt.Sprintf("Similarity: %.2f", sim.Similarity),
				ContentType: "article",
				Score:       sim.Similarity,
				PublishedAt: time.Now().Add(-time.Duration(rand.Intn(72)) * time.Hour),
			})
		}
	}

	return related, nil
}

func (r *InMemoryRecommendationRepository) GetSimilarUsers(ctx context.Context, userID int64, limit int) ([]SimilarUser, error) {
	// Return simulated similar users
	users := make([]SimilarUser, limit)
	for i := 0; i < limit; i++ {
		users[i] = SimilarUser{
			UserID:     int64(1000 + i),
			Nickname:   fmt.Sprintf("User_%d", 1000+i),
			Avatar:     fmt.Sprintf("https://api.dicebear.com/7.x/avataaars/svg?seed=%d", 1000+i),
			Similarity: 1.0 - float64(i)*0.1,
		}
	}
	return users, nil
}

func (r *InMemoryRecommendationRepository) RecordInteraction(ctx context.Context, interaction *UserInteraction) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	interaction.ID = int64(len(r.interactions) + 1)
	if interaction.CreatedAt.IsZero() {
		interaction.CreatedAt = time.Now()
	}
	r.interactions = append(r.interactions, *interaction)
	return nil
}

func (r *InMemoryRecommendationRepository) GetUserInteractions(ctx context.Context, userID int64, interactionType string, limit int) ([]UserInteraction, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	result := make([]UserInteraction, 0)
	for _, i := range r.interactions {
		if i.UserID == userID && (interactionType == "" || i.InteractionType == interactionType) {
			result = append(result, i)
		}
	}

	// Sort by created time (newest first)
	sort.Slice(result, func(i, j int) bool {
		return result[i].CreatedAt.After(result[j].CreatedAt)
	})

	if limit > 0 && len(result) > limit {
		result = result[:limit]
	}

	return result, nil
}

func (r *InMemoryRecommendationRepository) GetContentInteractions(ctx context.Context, contentID int64, interactionType string, limit int) ([]UserInteraction, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	result := make([]UserInteraction, 0)
	for _, i := range r.interactions {
		if i.ContentID == contentID && (interactionType == "" || i.InteractionType == interactionType) {
			result = append(result, i)
		}
	}

	if limit > 0 && len(result) > limit {
		result = result[:limit]
	}

	return result, nil
}

func (r *InMemoryRecommendationRepository) TrainModel(ctx context.Context, modelType string, dataFrom, dataTo string) (string, error) {
	jobID := fmt.Sprintf("train_%s_%d", modelType, time.Now().UnixNano())
	return jobID, nil
}

func (r *InMemoryRecommendationRepository) GetModelStatus(ctx context.Context, jobID string) (*RecommendationModel, error) {
	return &RecommendationModel{
		ID:        1,
		ModelType: "collaborative",
		Version:   "v1.0",
		Status:    "ready",
		TrainedAt: time.Now(),
	}, nil
}

func (r *InMemoryRecommendationRepository) UpdateContentSimilarity(ctx context.Context, similarity *ContentSimilarity) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.similarities = append(r.similarities, *similarity)
	return nil
}

func (r *InMemoryRecommendationRepository) GetContentSimilarities(ctx context.Context, contentID int64, simType string, limit int) ([]ContentSimilarity, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	result := make([]ContentSimilarity, 0)
	for _, sim := range r.similarities {
		if sim.ContentID1 == contentID && sim.SimType == simType {
			result = append(result, sim)
		}
	}

	sort.Slice(result, func(i, j int) bool {
		return result[i].Similarity > result[j].Similarity
	})

	if limit > 0 && len(result) > limit {
		result = result[:limit]
	}

	return result, nil
}

// InMemoryHotContentRepository is an in-memory implementation of HotContentRepository
type InMemoryHotContentRepository struct {
	hotContents []HotContent
	mu          sync.RWMutex
}

// NewInMemoryHotContentRepository creates a new in-memory hot content repository
func NewInMemoryHotContentRepository() HotContentRepository {
	repo := &InMemoryHotContentRepository{
		hotContents: make([]HotContent, 0),
	}
	// Seed with sample data
	repo.seed()
	return repo
}

func (r *InMemoryHotContentRepository) seed() {
	r.mu.Lock()
	defer r.mu.Unlock()

	// Generate 20 sample hot contents
	for i := 1; i <= 20; i++ {
		r.hotContents = append(r.hotContents, HotContent{
			ContentID:   int64(i),
			Title:       fmt.Sprintf("Hot Article %d", i),
			Summary:     fmt.Sprintf("This is a trending article about topic %d", i),
			ContentType: "article",
			Image:       fmt.Sprintf("https://picsum.photos/seed/%d/400/300", i),
			AuthorName:  fmt.Sprintf("Author %d", (i%5)+1),
			PVCount:     int64(10000 - i*500),
			UVCount:     int64(5000 - i*200),
			ClickCount:  int64(3000 - i*100),
			HotScore:    float64(100-i*4) / 100.0,
			Period:      "daily",
			PublishedAt: time.Now().Add(-time.Duration(i) * time.Hour),
		})
	}
}

func (r *InMemoryHotContentRepository) GetHotContents(ctx context.Context, period string, contentType string, categoryID int64, limit int) ([]HotContent, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	result := make([]HotContent, 0)
	for _, hc := range r.hotContents {
		if (period == "" || hc.Period == period) &&
			(contentType == "" || hc.ContentType == contentType) {
			result = append(result, hc)
		}
	}

	sort.Slice(result, func(i, j int) bool {
		return result[i].HotScore > result[j].HotScore
	})

	if limit > 0 && len(result) > limit {
		result = result[:limit]
	}

	return result, nil
}

func (r *InMemoryHotContentRepository) UpdateHotScore(ctx context.Context, contentID int64, score float64, period string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	for i, hc := range r.hotContents {
		if hc.ContentID == contentID && hc.Period == period {
			r.hotContents[i].HotScore = score
			return nil
		}
	}

	return nil
}

func (r *InMemoryHotContentRepository) CalculateHotScores(ctx context.Context, period string, config HotArticlesConfig) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	for i := range r.hotContents {
		hc := &r.hotContents[i]
		hoursSincePublished := time.Since(hc.PublishedAt).Hours()
		timeDecay := math.Exp(-hoursSincePublished / 24.0)

		baseScore := float64(hc.PVCount)*config.WeightPV +
			float64(hc.UVCount)*config.WeightUV +
			float64(hc.ClickCount)*config.WeightClick

		hc.HotScore = baseScore * timeDecay * config.WeightTime
	}

	return nil
}

func (r *InMemoryHotContentRepository) GetTopContents(ctx context.Context, period string, limit int) ([]HotContent, error) {
	return r.GetHotContents(ctx, period, "", 0, limit)
}

// InMemoryUserPreferenceRepository is an in-memory implementation of UserPreferenceRepository
type InMemoryUserPreferenceRepository struct {
	preferences map[int64]map[string]float64
	mu          sync.RWMutex
}

// NewInMemoryUserPreferenceRepository creates a new in-memory user preference repository
func NewInMemoryUserPreferenceRepository() UserPreferenceRepository {
	return &InMemoryUserPreferenceRepository{
		preferences: make(map[int64]map[string]float64),
	}
}

func (r *InMemoryUserPreferenceRepository) GetUserPreferences(ctx context.Context, userID int64) (map[string]float64, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	if prefs, ok := r.preferences[userID]; ok {
		return prefs, nil
	}

	return make(map[string]float64), nil
}

func (r *InMemoryUserPreferenceRepository) UpdateUserPreferences(ctx context.Context, userID int64, interactions []UserInteraction) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	prefs := make(map[string]float64)
	for _, interaction := range interactions {
		switch interaction.InteractionType {
		case "view":
			prefs[fmt.Sprintf("content_%d", interaction.ContentID)] += 1.0
		case "click":
			prefs[fmt.Sprintf("content_%d", interaction.ContentID)] += 2.0
		case "like":
			prefs[fmt.Sprintf("content_%d", interaction.ContentID)] += 3.0
		case "favorite":
			prefs[fmt.Sprintf("content_%d", interaction.ContentID)] += 4.0
		case "share":
			prefs[fmt.Sprintf("content_%d", interaction.ContentID)] += 5.0
		}
	}

	r.preferences[userID] = prefs
	return nil
}

func (r *InMemoryUserPreferenceRepository) GetUserTags(ctx context.Context, userID int64) ([]string, error) {
	return []string{"technology", "science", "business"}, nil
}

func (r *InMemoryUserPreferenceRepository) GetUserCategories(ctx context.Context, userID int64) ([]int64, error) {
	return []int64{1, 2, 3}, nil
}

// InMemoryContentVectorRepository is an in-memory implementation of ContentVectorRepository
type InMemoryContentVectorRepository struct {
	vectors map[int64][]float32
	mu      sync.RWMutex
}

// NewInMemoryContentVectorRepository creates a new in-memory content vector repository
func NewInMemoryContentVectorRepository() ContentVectorRepository {
	return &InMemoryContentVectorRepository{
		vectors: make(map[int64][]float32),
	}
}

func (r *InMemoryContentVectorRepository) GetContentVector(ctx context.Context, contentID int64) ([]float32, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	if vec, ok := r.vectors[contentID]; ok {
		return vec, nil
	}

	return nil, fmt.Errorf("vector not found for content %d", contentID)
}

func (r *InMemoryContentVectorRepository) UpdateContentVector(ctx context.Context, contentID int64, vector []float32) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.vectors[contentID] = vector
	return nil
}

func (r *InMemoryContentVectorRepository) FindSimilarByVector(ctx context.Context, vector []float32, limit int) ([]int64, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	type contentSimilarity struct {
		contentID  int64
		similarity float64
	}

	similarities := make([]contentSimilarity, 0, len(r.vectors))
	for id, vec := range r.vectors {
		sim := calculateCosineSimilarity(vector, vec)
		similarities = append(similarities, contentSimilarity{id, sim})
	}

	sort.Slice(similarities, func(i, j int) bool {
		return similarities[i].similarity > similarities[j].similarity
	})

	result := make([]int64, 0, limit)
	for i, s := range similarities {
		if i >= limit {
			break
		}
		result = append(result, s.contentID)
	}

	return result, nil
}

func (r *InMemoryContentVectorRepository) BatchUpdateVectors(ctx context.Context, vectors map[int64][]float32) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	for id, vec := range vectors {
		r.vectors[id] = vec
	}

	return nil
}