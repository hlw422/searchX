package ai

import (
	"time"
)

// VectorEmbedding represents a vector embedding for text
type VectorEmbedding struct {
	ID         string    `json:"id"`
	Text       string    `json:"text"`
	Vector     []float32 `json:"vector"`
	Dimensions int       `json:"dimensions"`
	Model      string    `json:"model"`
	CreatedAt  time.Time `json:"created_at"`
}

// VectorSearchResult represents a vector search result
type VectorSearchResult struct {
	ID       string             `json:"id"`
	Title    string             `json:"title"`
	Summary  string             `json:"summary"`
	Score    float64            `json:"score"`
	Metadata map[string]string  `json:"metadata,omitempty"`
}

// RAGContext represents a context for RAG
type RAGContext struct {
	Content    string  `json:"content"`
	Source     string  `json:"source"`
	Relevance  float64 `json:"relevance"`
	DocumentID string  `json:"document_id"`
}

// RAGAnswer represents a RAG answer
type RAGAnswer struct {
	Answer      string   `json:"answer"`
	Sources     []string `json:"sources"`
	Confidence  float64  `json:"confidence"`
	TokensUsed  int      `json:"tokens_used"`
	Model       string   `json:"model"`
}

// ChatMessage represents a chat message
type ChatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// ChatCompletion represents a chat completion result
type ChatCompletion struct {
	Content          string `json:"content"`
	Role             string `json:"role"`
	Model            string `json:"model"`
	PromptTokens     int    `json:"prompt_tokens"`
	CompletionTokens int    `json:"completion_tokens"`
	TotalTokens      int    `json:"total_tokens"`
}

// KeywordResult represents an extracted keyword
type KeywordResult struct {
	Keyword  string  `json:"keyword"`
	Weight   float64 `json:"weight"`
	Category string  `json:"category"`
}

// ClassificationResult represents a classification result
type ClassificationResult struct {
	Category string  `json:"category"`
	Score    float64 `json:"score"`
}

// SummaryResult represents a summary result
type SummaryResult struct {
	Summary          string  `json:"summary"`
	OriginalLength   int     `json:"original_length"`
	SummaryLength    int     `json:"summary_length"`
	CompressionRatio float64 `json:"compression_ratio"`
}

// TranslationResult represents a translation result
type TranslationResult struct {
	TranslatedText string  `json:"translated_text"`
	SourceLanguage  string  `json:"source_language"`
	TargetLanguage  string  `json:"target_language"`
	Confidence      float64 `json:"confidence"`
}

// VectorizeRequest represents a vectorization request
type VectorizeRequest struct {
	Text  string `json:"text"`
	Model string `json:"model"`
}

// VectorSearchRequest represents a vector search request
type VectorSearchRequest struct {
	Vector    []float32          `json:"vector"`
	Size      int                `json:"size"`
	Threshold float64            `json:"threshold"`
	IndexName string             `json:"index_name"`
	Filters   map[string]string  `json:"filters,omitempty"`
}

// HybridSearchRequest represents a hybrid search request
type HybridSearchRequest struct {
	Query        string            `json:"query"`
	Vector       []float32         `json:"vector"`
	Size         int               `json:"size"`
	TextWeight   float64           `json:"text_weight"`
	VectorWeight float64           `json:"vector_weight"`
	IndexName    string            `json:"index_name"`
	Filters      map[string]string `json:"filters,omitempty"`
}

// RAGRequest represents a RAG request
type RAGRequest struct {
	Question    string        `json:"question"`
	Contexts    []RAGContext  `json:"contexts"`
	Model       string        `json:"model"`
	MaxTokens   int           `json:"max_tokens"`
	Temperature float64       `json:"temperature"`
	SystemPrompt string       `json:"system_prompt"`
	History     []ChatMessage `json:"history,omitempty"`
}

// SummarizeRequest represents a summarize request
type SummarizeRequest struct {
	Text      string `json:"text"`
	MaxLength int    `json:"max_length"`
	Style     string `json:"style"`
	Language  string `json:"language"`
}

// ExtractKeywordsRequest represents an extract keywords request
type ExtractKeywordsRequest struct {
	Text       string `json:"text"`
	MaxKeywords int   `json:"max_keywords"`
	Language   string `json:"language"`
}

// ClassifyContentRequest represents a classify content request
type ClassifyContentRequest struct {
	Text       string   `json:"text"`
	Categories []string `json:"categories"`
	Language   string   `json:"language"`
}

// TranslateRequest represents a translate request
type TranslateRequest struct {
	Text           string `json:"text"`
	SourceLanguage string `json:"source_language"`
	TargetLanguage string `json:"target_language"`
}

// DocumentVector represents a document with its vector embedding
type DocumentVector struct {
	DocumentID string    `json:"document_id"`
	Title      string    `json:"title"`
	Content    string    `json:"content"`
	Vector     []float32 `json:"vector"`
	IndexName  string    `json:"index_name"`
	Metadata   map[string]string `json:"metadata,omitempty"`
	UpdatedAt  time.Time `json:"updated_at"`
}