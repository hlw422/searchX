package ai

import (
	"context"
)

// VectorRepository defines the interface for vector operations
type VectorRepository interface {
	// IndexVector indexes a document with its vector embedding
	IndexVector(ctx context.Context, doc *DocumentVector) error

	// BulkIndexVectors indexes multiple documents with vector embeddings
	BulkIndexVectors(ctx context.Context, docs []*DocumentVector) error

	// DeleteVector deletes a vector by document ID
	DeleteVector(ctx context.Context, documentID string, indexName string) error

	// SearchByVector performs a vector similarity search
	SearchByVector(ctx context.Context, indexName string, vector []float32, size int, threshold float64) ([]VectorSearchResult, error)

	// HybridSearch performs a hybrid search (BM25 + vector)
	HybridSearch(ctx context.Context, indexName string, query string, vector []float32, size int, textWeight, vectorWeight float64) ([]VectorSearchResult, error)

	// GetVector retrieves a vector by document ID
	GetVector(ctx context.Context, documentID string, indexName string) (*DocumentVector, error)

	// CountVectors counts vectors in an index
	CountVectors(ctx context.Context, indexName string) (int64, error)
}

// EmbeddingRepository defines the interface for embedding operations
type EmbeddingRepository interface {
	// GenerateEmbedding generates a vector embedding for text
	GenerateEmbedding(ctx context.Context, text string, model string) ([]float32, error)

	// BatchGenerateEmbeddings generates vector embeddings for multiple texts
	BatchGenerateEmbeddings(ctx context.Context, texts []string, model string) ([][]float32, error)

	// GetModels returns available embedding models
	GetModels(ctx context.Context) ([]string, error)
}

// LLMRepository defines the interface for LLM operations
type LLMRepository interface {
	// ChatCompletion generates a chat completion
	ChatCompletion(ctx context.Context, messages []ChatMessage, model string, maxTokens int, temperature float64) (*ChatCompletion, error)

	// StreamChatCompletion generates a streaming chat completion
	StreamChatCompletion(ctx context.Context, messages []ChatMessage, model string, maxTokens int, temperature float64) (<-chan ChatCompletion, error)

	// GetModels returns available LLM models
	GetModels(ctx context.Context) ([]string, error)
}

// RAGRepository defines the interface for RAG operations
type RAGRepository interface {
	// AnswerWithRAG generates an answer using RAG
	AnswerWithRAG(ctx context.Context, req *RAGRequest) (*RAGAnswer, error)

	// RetrieveContext retrieves relevant context for a question
	RetrieveContext(ctx context.Context, question string, indexName string, limit int) ([]RAGContext, error)
}