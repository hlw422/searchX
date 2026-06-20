package ai

import (
	"context"
	"fmt"
	"math"
	"sort"
	"strings"
	"sync"
	"time"
)

// InMemoryVectorRepository is an in-memory implementation for development/testing
type InMemoryVectorRepository struct {
	documents map[string]*DocumentVector
	mu        sync.RWMutex
}

// NewInMemoryVectorRepository creates a new in-memory vector repository
func NewInMemoryVectorRepository() VectorRepository {
	return &InMemoryVectorRepository{
		documents: make(map[string]*DocumentVector),
	}
}

func (r *InMemoryVectorRepository) IndexVector(ctx context.Context, doc *DocumentVector) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if doc.UpdatedAt.IsZero() {
		doc.UpdatedAt = time.Now()
	}
	r.documents[doc.DocumentID] = doc
	return nil
}

func (r *InMemoryVectorRepository) BulkIndexVectors(ctx context.Context, docs []*DocumentVector) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	for _, doc := range docs {
		if doc.UpdatedAt.IsZero() {
			doc.UpdatedAt = time.Now()
		}
		r.documents[doc.DocumentID] = doc
	}
	return nil
}

func (r *InMemoryVectorRepository) DeleteVector(ctx context.Context, documentID string, indexName string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	delete(r.documents, documentID)
	return nil
}

func (r *InMemoryVectorRepository) SearchByVector(ctx context.Context, indexName string, vector []float32, size int, threshold float64) ([]VectorSearchResult, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	type scored struct {
		doc   *DocumentVector
		score float64
	}

	results := make([]scored, 0)
	for _, doc := range r.documents {
		if len(doc.Vector) == 0 {
			continue
		}
		similarity := cosineSimilarity(vector, doc.Vector)
		if similarity >= threshold {
			results = append(results, scored{doc, similarity})
		}
	}

	sort.Slice(results, func(i, j int) bool {
		return results[i].score > results[j].score
	})

	if size > 0 && len(results) > size {
		results = results[:size]
	}

	searchResults := make([]VectorSearchResult, len(results))
	for i, r := range results {
		searchResults[i] = VectorSearchResult{
			ID:       r.doc.DocumentID,
			Title:    r.doc.Title,
			Summary:  truncateString(r.doc.Content, 200),
			Score:    r.score,
			Metadata: r.doc.Metadata,
		}
	}

	return searchResults, nil
}

func (r *InMemoryVectorRepository) HybridSearch(ctx context.Context, indexName string, query string, vector []float32, size int, textWeight, vectorWeight float64) ([]VectorSearchResult, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	type scored struct {
		doc   *DocumentVector
		score float64
	}

	results := make([]scored, 0)
	queryLower := strings.ToLower(query)

	for _, doc := range r.documents {
		// Text matching score (simple keyword matching)
		textScore := 0.0
		if strings.Contains(strings.ToLower(doc.Title), queryLower) {
			textScore += 0.5
		}
		if strings.Contains(strings.ToLower(doc.Content), queryLower) {
			textScore += 0.3
		}

		// Vector similarity score
		vectorScore := 0.0
		if len(doc.Vector) > 0 && len(vector) > 0 {
			vectorScore = cosineSimilarity(vector, doc.Vector)
		}

		// Combined score
		combinedScore := textScore*textWeight + vectorScore*vectorWeight
		if combinedScore > 0 {
			results = append(results, scored{doc, combinedScore})
		}
	}

	sort.Slice(results, func(i, j int) bool {
		return results[i].score > results[j].score
	})

	if size > 0 && len(results) > size {
		results = results[:size]
	}

	searchResults := make([]VectorSearchResult, len(results))
	for i, r := range results {
		searchResults[i] = VectorSearchResult{
			ID:       r.doc.DocumentID,
			Title:    r.doc.Title,
			Summary:  truncateString(r.doc.Content, 200),
			Score:    r.score,
			Metadata: r.doc.Metadata,
		}
	}

	return searchResults, nil
}

func (r *InMemoryVectorRepository) GetVector(ctx context.Context, documentID string, indexName string) (*DocumentVector, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	if doc, ok := r.documents[documentID]; ok {
		return doc, nil
	}
	return nil, fmt.Errorf("document not found: %s", documentID)
}

func (r *InMemoryVectorRepository) CountVectors(ctx context.Context, indexName string) (int64, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	return int64(len(r.documents)), nil
}

// InMemoryEmbeddingRepository is an in-memory implementation for development/testing
type InMemoryEmbeddingRepository struct {
	models []string
}

// NewInMemoryEmbeddingRepository creates a new in-memory embedding repository
func NewInMemoryEmbeddingRepository() EmbeddingRepository {
	return &InMemoryEmbeddingRepository{
		models: []string{"text-embedding-ada-002", "text-embedding-3-small", "text-embedding-3-large"},
	}
}

func (r *InMemoryEmbeddingRepository) GenerateEmbedding(ctx context.Context, text string, model string) ([]float32, error) {
	// Generate a simple hash-based vector for testing
	// In production, this would call OpenAI or similar API
	vector := make([]float32, 1536) // ada-002 dimensions
	for i := range vector {
		vector[i] = float32(math.Sin(float64(i) * float64(len(text)) * 0.01))
	}
	return vector, nil
}

func (r *InMemoryEmbeddingRepository) BatchGenerateEmbeddings(ctx context.Context, texts []string, model string) ([][]float32, error) {
	vectors := make([][]float32, len(texts))
	for i, text := range texts {
		vec, err := r.GenerateEmbedding(ctx, text, model)
		if err != nil {
			return nil, err
		}
		vectors[i] = vec
	}
	return vectors, nil
}

func (r *InMemoryEmbeddingRepository) GetModels(ctx context.Context) ([]string, error) {
	return r.models, nil
}

// InMemoryLLMRepository is an in-memory implementation for development/testing
type InMemoryLLMRepository struct {
	models []string
}

// NewInMemoryLLMRepository creates a new in-memory LLM repository
func NewInMemoryLLMRepository() LLMRepository {
	return &InMemoryLLMRepository{
		models: []string{"gpt-3.5-turbo", "gpt-4", "gpt-4-turbo"},
	}
}

func (r *InMemoryLLMRepository) ChatCompletion(ctx context.Context, messages []ChatMessage, model string, maxTokens int, temperature float64) (*ChatCompletion, error) {
	// Generate a simple response for testing
	// In production, this would call OpenAI or similar API
	lastMessage := ""
	if len(messages) > 0 {
		lastMessage = messages[len(messages)-1].Content
	}

	response := fmt.Sprintf("This is a simulated AI response to: %s", truncateString(lastMessage, 50))

	return &ChatCompletion{
		Content:          response,
		Role:             "assistant",
		Model:            model,
		PromptTokens:     len(lastMessage) / 4,
		CompletionTokens: len(response) / 4,
		TotalTokens:      (len(lastMessage) + len(response)) / 4,
	}, nil
}

func (r *InMemoryLLMRepository) StreamChatCompletion(ctx context.Context, messages []ChatMessage, model string, maxTokens int, temperature float64) (<-chan ChatCompletion, error) {
	ch := make(chan ChatCompletion, 1)
	go func() {
		defer close(ch)
		completion, _ := r.ChatCompletion(ctx, messages, model, maxTokens, temperature)
		ch <- *completion
	}()
	return ch, nil
}

func (r *InMemoryLLMRepository) GetModels(ctx context.Context) ([]string, error) {
	return r.models, nil
}

// InMemoryRAGRepository is an in-memory implementation for development/testing
type InMemoryRAGRepository struct {
	vectorRepo VectorRepository
	llmRepo    LLMRepository
}

// NewInMemoryRAGRepository creates a new in-memory RAG repository
func NewInMemoryRAGRepository(vectorRepo VectorRepository, llmRepo LLMRepository) RAGRepository {
	return &InMemoryRAGRepository{
		vectorRepo: vectorRepo,
		llmRepo:    llmRepo,
	}
}

func (r *InMemoryRAGRepository) AnswerWithRAG(ctx context.Context, req *RAGRequest) (*RAGAnswer, error) {
	// Build context from RAG contexts
	contextText := ""
	for i, ctx := range req.Contexts {
		contextText += fmt.Sprintf("\n[%d] %s (Source: %s, Relevance: %.2f)\n", i+1, ctx.Content, ctx.Source, ctx.Relevance)
	}

	// Build prompt
	systemPrompt := req.SystemPrompt
	if systemPrompt == "" {
		systemPrompt = "You are a helpful assistant that answers questions based on the provided context. If the context doesn't contain enough information, say so."
	}

	prompt := fmt.Sprintf("Based on the following context, answer the question.\n\nContext:%s\n\nQuestion: %s", contextText, req.Question)

	messages := []ChatMessage{
		{Role: "system", Content: systemPrompt},
		{Role: "user", Content: prompt},
	}

	// Use LLM for answer generation
	completion, err := r.llmRepo.ChatCompletion(ctx, messages, req.Model, req.MaxTokens, req.Temperature)
	if err != nil {
		return nil, err
	}

	// Extract sources
	sources := make([]string, 0)
	for _, ctx := range req.Contexts {
		if ctx.Source != "" {
			sources = append(sources, ctx.Source)
		}
	}

	return &RAGAnswer{
		Answer:     completion.Content,
		Sources:    sources,
		Confidence: 0.85, // Placeholder confidence
		TokensUsed: completion.TotalTokens,
		Model:      completion.Model,
	}, nil
}

func (r *InMemoryRAGRepository) RetrieveContext(ctx context.Context, question string, indexName string, limit int) ([]RAGContext, error) {
	// Generate a simple embedding for the question
	embeddingRepo := NewInMemoryEmbeddingRepository()
	vector, err := embeddingRepo.GenerateEmbedding(ctx, question, "text-embedding-ada-002")
	if err != nil {
		return nil, err
	}

	// Search for similar documents
	results, err := r.vectorRepo.SearchByVector(ctx, indexName, vector, limit, 0.5)
	if err != nil {
		return nil, err
	}

	// Convert to RAG contexts
	contexts := make([]RAGContext, len(results))
	for i, result := range results {
		contexts[i] = RAGContext{
			Content:    result.Summary,
			Source:     result.Title,
			Relevance:  result.Score,
			DocumentID: result.ID,
		}
	}

	return contexts, nil
}

// Helper function for cosine similarity
func cosineSimilarity(a, b []float32) float64 {
	if len(a) != len(b) || len(a) == 0 {
		return 0.0
	}

	var dotProduct, normA, normB float64
	for i := range a {
		dotProduct += float64(a[i]) * float64(b[i])
		normA += float64(a[i]) * float64(a[i])
		normB += float64(b[i]) * float64(b[i])
	}

	if normA == 0 || normB == 0 {
		return 0.0
	}

	return dotProduct / (math.Sqrt(normA) * math.Sqrt(normB))
}