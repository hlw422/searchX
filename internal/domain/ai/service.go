package ai

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/rs/zerolog"
)

// AIService defines the interface for AI operations
type AIService interface {
	// Vectorize generates vector embeddings for text
	Vectorize(ctx context.Context, req *VectorizeRequest) (*VectorEmbedding, error)

	// VectorSearch performs a vector similarity search
	VectorSearch(ctx context.Context, req *VectorSearchRequest) ([]VectorSearchResult, int64, error)

	// HybridSearch performs a hybrid search (BM25 + vector)
	HybridSearch(ctx context.Context, req *HybridSearchRequest) ([]VectorSearchResult, int64, int64, error)

	// RAGAnswer generates an answer using RAG
	RAGAnswer(ctx context.Context, req *RAGRequest) (*RAGAnswer, error)

	// Summarize generates a summary of text content
	Summarize(ctx context.Context, req *SummarizeRequest) (*SummaryResult, error)

	// ExtractKeywords extracts keywords from text
	ExtractKeywords(ctx context.Context, req *ExtractKeywordsRequest) ([]KeywordResult, error)

	// ClassifyContent classifies content into categories
	ClassifyContent(ctx context.Context, req *ClassifyContentRequest) ([]ClassificationResult, string, float64, error)

	// TranslateText translates text to target language
	TranslateText(ctx context.Context, req *TranslateRequest) (*TranslationResult, error)

	// ChatCompletion provides a conversational AI response
	ChatCompletion(ctx context.Context, messages []ChatMessage, model string, maxTokens int, temperature float64) (*ChatCompletion, error)
}

// aiService implements AIService
type aiService struct {
	vectorRepo   VectorRepository
	embeddingRepo EmbeddingRepository
	llmRepo      LLMRepository
	ragRepo      RAGRepository
	log          zerolog.Logger
}

// NewAIService creates a new AI service
func NewAIService(
	vectorRepo VectorRepository,
	embeddingRepo EmbeddingRepository,
	llmRepo LLMRepository,
	ragRepo RAGRepository,
	log zerolog.Logger,
) AIService {
	return &aiService{
		vectorRepo:   vectorRepo,
		embeddingRepo: embeddingRepo,
		llmRepo:      llmRepo,
		ragRepo:      ragRepo,
		log:          log.With().Str("service", "ai").Logger(),
	}
}

// Vectorize generates vector embeddings for text
func (s *aiService) Vectorize(ctx context.Context, req *VectorizeRequest) (*VectorEmbedding, error) {
	start := time.Now()

	s.log.Info().
		Str("text", truncateString(req.Text, 100)).
		Str("model", req.Model).
		Msg("Vectorizing text")

	// Generate embedding
	vector, err := s.embeddingRepo.GenerateEmbedding(ctx, req.Text, req.Model)
	if err != nil {
		s.log.Error().Err(err).Msg("Failed to generate embedding")
		return nil, fmt.Errorf("failed to generate embedding: %w", err)
	}

	result := &VectorEmbedding{
		ID:         fmt.Sprintf("vec_%d", time.Now().UnixNano()),
		Text:       req.Text,
		Vector:     vector,
		Dimensions: len(vector),
		Model:      req.Model,
		CreatedAt:  time.Now(),
	}

	s.log.Info().
		Int("dimensions", len(vector)).
		Int64("took_ms", time.Since(start).Milliseconds()).
		Msg("Vectorization completed")

	return result, nil
}

// VectorSearch performs a vector similarity search
func (s *aiService) VectorSearch(ctx context.Context, req *VectorSearchRequest) ([]VectorSearchResult, int64, error) {
	start := time.Now()

	s.log.Info().
		Int("vector_size", len(req.Vector)).
		Int("size", req.Size).
		Str("index", req.IndexName).
		Msg("Performing vector search")

	results, err := s.vectorRepo.SearchByVector(ctx, req.IndexName, req.Vector, req.Size, req.Threshold)
	if err != nil {
		s.log.Error().Err(err).Msg("Vector search failed")
		return nil, 0, fmt.Errorf("vector search failed: %w", err)
	}

	s.log.Info().
		Int("results", len(results)).
		Int64("took_ms", time.Since(start).Milliseconds()).
		Msg("Vector search completed")

	return results, int64(len(results)), nil
}

// HybridSearch performs a hybrid search (BM25 + vector)
func (s *aiService) HybridSearch(ctx context.Context, req *HybridSearchRequest) ([]VectorSearchResult, int64, int64, error) {
	start := time.Now()

	s.log.Info().
		Str("query", req.Query).
		Int("vector_size", len(req.Vector)).
		Int("size", req.Size).
		Float64("text_weight", req.TextWeight).
		Float64("vector_weight", req.VectorWeight).
		Msg("Performing hybrid search")

	results, err := s.vectorRepo.HybridSearch(ctx, req.IndexName, req.Query, req.Vector, req.Size, req.TextWeight, req.VectorWeight)
	if err != nil {
		s.log.Error().Err(err).Msg("Hybrid search failed")
		return nil, 0, 0, fmt.Errorf("hybrid search failed: %w", err)
	}

	took := time.Since(start).Milliseconds()

	s.log.Info().
		Int("results", len(results)).
		Int64("took_ms", took).
		Msg("Hybrid search completed")

	return results, int64(len(results)), took, nil
}

// RAGAnswer generates an answer using RAG
func (s *aiService) RAGAnswer(ctx context.Context, req *RAGRequest) (*RAGAnswer, error) {
	start := time.Now()

	s.log.Info().
		Str("question", truncateString(req.Question, 100)).
		Int("contexts", len(req.Contexts)).
		Str("model", req.Model).
		Msg("Generating RAG answer")

	// If no contexts provided, retrieve them
	if len(req.Contexts) == 0 {
		s.log.Info().Msg("No contexts provided, retrieving from index")
		// Use a default index name or retrieve from vector store
		indexName := "searchx-content"
		contexts, err := s.ragRepo.RetrieveContext(ctx, req.Question, indexName, 5)
		if err != nil {
			s.log.Error().Err(err).Msg("Failed to retrieve context")
			// Continue without context
		} else {
			req.Contexts = contexts
		}
	}

	// Generate RAG answer
	answer, err := s.ragRepo.AnswerWithRAG(ctx, req)
	if err != nil {
		s.log.Error().Err(err).Msg("Failed to generate RAG answer")
		return nil, fmt.Errorf("failed to generate RAG answer: %w", err)
	}

	s.log.Info().
		Int("answer_length", len(answer.Answer)).
		Float64("confidence", answer.Confidence).
		Int("tokens_used", answer.TokensUsed).
		Int64("took_ms", time.Since(start).Milliseconds()).
		Msg("RAG answer generated")

	return answer, nil
}

// Summarize generates a summary of text content
func (s *aiService) Summarize(ctx context.Context, req *SummarizeRequest) (*SummaryResult, error) {
	start := time.Now()

	s.log.Info().
		Int("text_length", len(req.Text)).
		Int("max_length", req.MaxLength).
		Str("style", req.Style).
		Msg("Generating summary")

	// Build prompt for summarization
	prompt := fmt.Sprintf("Please summarize the following text in %s style. Maximum length: %d characters.\n\nText:\n%s", 
		req.Style, req.MaxLength, req.Text)

	messages := []ChatMessage{
		{Role: "system", Content: "You are a helpful assistant that summarizes text."},
		{Role: "user", Content: prompt},
	}

	// Use LLM for summarization
	completion, err := s.llmRepo.ChatCompletion(ctx, messages, "gpt-3.5-turbo", 1000, 0.3)
	if err != nil {
		s.log.Error().Err(err).Msg("Failed to generate summary")
		return nil, fmt.Errorf("failed to generate summary: %w", err)
	}

	result := &SummaryResult{
		Summary:          completion.Content,
		OriginalLength:   len(req.Text),
		SummaryLength:    len(completion.Content),
		CompressionRatio: float64(len(completion.Content)) / float64(len(req.Text)),
	}

	s.log.Info().
		Int("original_length", result.OriginalLength).
		Int("summary_length", result.SummaryLength).
		Float64("compression_ratio", result.CompressionRatio).
		Int64("took_ms", time.Since(start).Milliseconds()).
		Msg("Summary generated")

	return result, nil
}

// ExtractKeywords extracts keywords from text
func (s *aiService) ExtractKeywords(ctx context.Context, req *ExtractKeywordsRequest) ([]KeywordResult, error) {
	start := time.Now()

	s.log.Info().
		Int("text_length", len(req.Text)).
		Int("max_keywords", req.MaxKeywords).
		Str("language", req.Language).
		Msg("Extracting keywords")

	// Build prompt for keyword extraction
	prompt := fmt.Sprintf("Extract the top %d keywords from the following text. Return them as a JSON array with objects containing 'keyword', 'weight' (0-1), and 'category' fields.\n\nText:\n%s", 
		req.MaxKeywords, req.Text)

	messages := []ChatMessage{
		{Role: "system", Content: "You are a helpful assistant that extracts keywords from text."},
		{Role: "user", Content: prompt},
	}

	// Use LLM for keyword extraction
	completion, err := s.llmRepo.ChatCompletion(ctx, messages, "gpt-3.5-turbo", 1000, 0.1)
	if err != nil {
		s.log.Error().Err(err).Msg("Failed to extract keywords")
		return nil, fmt.Errorf("failed to extract keywords: %w", err)
	}

	// Parse keywords from response (simplified - in production use proper JSON parsing)
	keywords := parseKeywords(completion.Content, req.MaxKeywords)

	s.log.Info().
		Int("keywords", len(keywords)).
		Int64("took_ms", time.Since(start).Milliseconds()).
		Msg("Keywords extracted")

	return keywords, nil
}

// ClassifyContent classifies content into categories
func (s *aiService) ClassifyContent(ctx context.Context, req *ClassifyContentRequest) ([]ClassificationResult, string, float64, error) {
	start := time.Now()

	s.log.Info().
		Int("text_length", len(req.Text)).
		Int("categories", len(req.Categories)).
		Msg("Classifying content")

	// Build prompt for classification
	categoriesStr := strings.Join(req.Categories, ", ")
	prompt := fmt.Sprintf("Classify the following text into one of these categories: [%s]. Return a JSON array with objects containing 'category' and 'score' (0-1) fields, sorted by score descending.\n\nText:\n%s", 
		categoriesStr, req.Text)

	messages := []ChatMessage{
		{Role: "system", Content: "You are a helpful assistant that classifies text into categories."},
		{Role: "user", Content: prompt},
	}

	// Use LLM for classification
	completion, err := s.llmRepo.ChatCompletion(ctx, messages, "gpt-3.5-turbo", 1000, 0.1)
	if err != nil {
		s.log.Error().Err(err).Msg("Failed to classify content")
		return nil, "", 0, fmt.Errorf("failed to classify content: %w", err)
	}

	// Parse classification results (simplified)
	results := parseClassification(completion.Content)
	topCategory := ""
	topConfidence := 0.0
	if len(results) > 0 {
		topCategory = results[0].Category
		topConfidence = results[0].Score
	}

	s.log.Info().
		Str("top_category", topCategory).
		Float64("confidence", topConfidence).
		Int64("took_ms", time.Since(start).Milliseconds()).
		Msg("Content classified")

	return results, topCategory, topConfidence, nil
}

// TranslateText translates text to target language
func (s *aiService) TranslateText(ctx context.Context, req *TranslateRequest) (*TranslationResult, error) {
	start := time.Now()

	s.log.Info().
		Int("text_length", len(req.Text)).
		Str("source", req.SourceLanguage).
		Str("target", req.TargetLanguage).
		Msg("Translating text")

	// Build prompt for translation
	prompt := fmt.Sprintf("Translate the following text from %s to %s. Only return the translated text.\n\nText:\n%s", 
		req.SourceLanguage, req.TargetLanguage, req.Text)

	messages := []ChatMessage{
		{Role: "system", Content: "You are a helpful assistant that translates text."},
		{Role: "user", Content: prompt},
	}

	// Use LLM for translation
	completion, err := s.llmRepo.ChatCompletion(ctx, messages, "gpt-3.5-turbo", 2000, 0.3)
	if err != nil {
		s.log.Error().Err(err).Msg("Failed to translate text")
		return nil, fmt.Errorf("failed to translate text: %w", err)
	}

	result := &TranslationResult{
		TranslatedText: completion.Content,
		SourceLanguage:  req.SourceLanguage,
		TargetLanguage:  req.TargetLanguage,
		Confidence:      0.95, // Placeholder confidence
	}

	s.log.Info().
		Int("translated_length", len(result.TranslatedText)).
		Int64("took_ms", time.Since(start).Milliseconds()).
		Msg("Translation completed")

	return result, nil
}

// ChatCompletion provides a conversational AI response
func (s *aiService) ChatCompletion(ctx context.Context, messages []ChatMessage, model string, maxTokens int, temperature float64) (*ChatCompletion, error) {
	start := time.Now()

	s.log.Info().
		Int("messages", len(messages)).
		Str("model", model).
		Int("max_tokens", maxTokens).
		Msg("Generating chat completion")

	completion, err := s.llmRepo.ChatCompletion(ctx, messages, model, maxTokens, temperature)
	if err != nil {
		s.log.Error().Err(err).Msg("Failed to generate chat completion")
		return nil, fmt.Errorf("failed to generate chat completion: %w", err)
	}

	s.log.Info().
		Int("completion_length", len(completion.Content)).
		Int("total_tokens", completion.TotalTokens).
		Int64("took_ms", time.Since(start).Milliseconds()).
		Msg("Chat completion generated")

	return completion, nil
}

// Helper functions

func truncateString(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen] + "..."
}

func parseKeywords(content string, maxKeywords int) []KeywordResult {
	// Simplified parsing - in production use proper JSON parsing
	keywords := make([]KeywordResult, 0, maxKeywords)
	lines := strings.Split(content, "\n")
	for i, line := range lines {
		if i >= maxKeywords {
			break
		}
		line = strings.TrimSpace(line)
		if line != "" {
			keywords = append(keywords, KeywordResult{
				Keyword:  line,
				Weight:   1.0 - float64(i)*0.1,
				Category: "general",
			})
		}
	}
	return keywords
}

func parseClassification(content string) []ClassificationResult {
	// Simplified parsing - in production use proper JSON parsing
	results := make([]ClassificationResult, 0)
	lines := strings.Split(content, "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line != "" {
			results = append(results, ClassificationResult{
				Category: line,
				Score:    0.8,
			})
		}
	}
	return results
}