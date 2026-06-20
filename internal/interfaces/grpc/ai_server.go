package grpc

import (
	"context"

	"github.com/searchx/searchx/internal/domain/ai"
	pb "github.com/searchx/searchx/api/proto/ai/v1"
	"github.com/rs/zerolog"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// AIServer implements the gRPC AIService
type AIServer struct {
	pb.UnimplementedAIServiceServer
	aiService ai.AIService
	log       zerolog.Logger
}

// NewAIServer creates a new gRPC AI server
func NewAIServer(aiService ai.AIService, log zerolog.Logger) *AIServer {
	return &AIServer{
		aiService: aiService,
		log:       log.With().Str("service", "grpc_ai").Logger(),
	}
}

// Vectorize generates vector embeddings for text
func (s *AIServer) Vectorize(ctx context.Context, req *pb.VectorizeRequest) (*pb.VectorizeResponse, error) {
	s.log.Info().
		Str("text", truncateString(req.GetText(), 100)).
		Str("model", req.GetModel()).
		Msg("gRPC Vectorize request")

	result, err := s.aiService.Vectorize(ctx, &ai.VectorizeRequest{
		Text:  req.GetText(),
		Model: req.GetModel(),
	})
	if err != nil {
		s.log.Error().Err(err).Msg("Vectorize failed")
		return nil, status.Errorf(codes.Internal, "vectorize failed: %v", err)
	}

	return &pb.VectorizeResponse{
		Vector:     result.Vector,
		Dimensions: int32(result.Dimensions),
		Model:      result.Model,
	}, nil
}

// VectorSearch performs a vector similarity search
func (s *AIServer) VectorSearch(ctx context.Context, req *pb.VectorSearchRequest) (*pb.VectorSearchResponse, error) {
	s.log.Info().
		Int("vector_size", len(req.GetVector())).
		Int32("size", req.GetSize()).
		Msg("gRPC VectorSearch request")

	results, total, err := s.aiService.VectorSearch(ctx, &ai.VectorSearchRequest{
		Vector:    req.GetVector(),
		Size:      int(req.GetSize()),
		Threshold: float64(req.GetThreshold()),
		IndexName: req.GetIndexName(),
		Filters:   req.GetFilters(),
	})
	if err != nil {
		s.log.Error().Err(err).Msg("VectorSearch failed")
		return nil, status.Errorf(codes.Internal, "vector search failed: %v", err)
	}

	pbResults := make([]*pb.VectorSearchResult, len(results))
	for i, r := range results {
		pbResults[i] = &pb.VectorSearchResult{
			Id:       r.ID,
			Title:    r.Title,
			Summary:  r.Summary,
			Score:    float32(r.Score),
			Metadata: r.Metadata,
		}
	}

	return &pb.VectorSearchResponse{
		Results: pbResults,
		Total:   total,
	}, nil
}

// HybridSearch performs a hybrid search (BM25 + vector)
func (s *AIServer) HybridSearch(ctx context.Context, req *pb.HybridSearchRequest) (*pb.HybridSearchResponse, error) {
	s.log.Info().
		Str("query", req.GetQuery()).
		Int("vector_size", len(req.GetVector())).
		Int32("size", req.GetSize()).
		Msg("gRPC HybridSearch request")

	results, total, took, err := s.aiService.HybridSearch(ctx, &ai.HybridSearchRequest{
		Query:        req.GetQuery(),
		Vector:       req.GetVector(),
		Size:         int(req.GetSize()),
		TextWeight:   float64(req.GetTextWeight()),
		VectorWeight: float64(req.GetVectorWeight()),
		IndexName:    req.GetIndexName(),
		Filters:      req.GetFilters(),
	})
	if err != nil {
		s.log.Error().Err(err).Msg("HybridSearch failed")
		return nil, status.Errorf(codes.Internal, "hybrid search failed: %v", err)
	}

	pbResults := make([]*pb.VectorSearchResult, len(results))
	for i, r := range results {
		pbResults[i] = &pb.VectorSearchResult{
			Id:       r.ID,
			Title:    r.Title,
			Summary:  r.Summary,
			Score:    float32(r.Score),
			Metadata: r.Metadata,
		}
	}

	return &pb.HybridSearchResponse{
		Results: pbResults,
		Total:   total,
		Took:    took,
	}, nil
}

// RAGAnswer generates an answer using RAG
func (s *AIServer) RAGAnswer(ctx context.Context, req *pb.RAGAnswerRequest) (*pb.RAGAnswerResponse, error) {
	s.log.Info().
		Str("question", truncateString(req.GetQuestion(), 100)).
		Int("contexts", len(req.GetContexts())).
		Str("model", req.GetModel()).
		Msg("gRPC RAGAnswer request")

	// Convert contexts
	contexts := make([]ai.RAGContext, len(req.GetContexts()))
	for i, c := range req.GetContexts() {
		contexts[i] = ai.RAGContext{
			Content:    c.GetContent(),
			Source:     c.GetSource(),
			Relevance:  float64(c.GetRelevance()),
			DocumentID: c.GetDocumentId(),
		}
	}

	// Convert history
	history := make([]ai.ChatMessage, len(req.GetHistory()))
	for i, m := range req.GetHistory() {
		history[i] = ai.ChatMessage{
			Role:    m.GetRole(),
			Content: m.GetContent(),
		}
	}

	result, err := s.aiService.RAGAnswer(ctx, &ai.RAGRequest{
		Question:     req.GetQuestion(),
		Contexts:     contexts,
		Model:        req.GetModel(),
		MaxTokens:    int(req.GetMaxTokens()),
		Temperature:  float64(req.GetTemperature()),
		SystemPrompt: req.GetSystemPrompt(),
		History:      history,
	})
	if err != nil {
		s.log.Error().Err(err).Msg("RAGAnswer failed")
		return nil, status.Errorf(codes.Internal, "RAG answer failed: %v", err)
	}

	return &pb.RAGAnswerResponse{
		Answer:     result.Answer,
		Sources:    result.Sources,
		Confidence: result.Confidence,
		TokensUsed: int32(result.TokensUsed),
		Model:      result.Model,
	}, nil
}

// Summarize generates a summary of text content
func (s *AIServer) Summarize(ctx context.Context, req *pb.SummarizeRequest) (*pb.SummarizeResponse, error) {
	s.log.Info().
		Int("text_length", len(req.GetText())).
		Int32("max_length", req.GetMaxLength()).
		Msg("gRPC Summarize request")

	result, err := s.aiService.Summarize(ctx, &ai.SummarizeRequest{
		Text:      req.GetText(),
		MaxLength: int(req.GetMaxLength()),
		Style:     req.GetStyle(),
		Language:  req.GetLanguage(),
	})
	if err != nil {
		s.log.Error().Err(err).Msg("Summarize failed")
		return nil, status.Errorf(codes.Internal, "summarize failed: %v", err)
	}

	return &pb.SummarizeResponse{
		Summary:          result.Summary,
		OriginalLength:   int32(result.OriginalLength),
		SummaryLength:    int32(result.SummaryLength),
		CompressionRatio: float32(result.CompressionRatio),
	}, nil
}

// ExtractKeywords extracts keywords from text
func (s *AIServer) ExtractKeywords(ctx context.Context, req *pb.ExtractKeywordsRequest) (*pb.ExtractKeywordsResponse, error) {
	s.log.Info().
		Int("text_length", len(req.GetText())).
		Int32("max_keywords", req.GetMaxKeywords()).
		Msg("gRPC ExtractKeywords request")

	results, err := s.aiService.ExtractKeywords(ctx, &ai.ExtractKeywordsRequest{
		Text:        req.GetText(),
		MaxKeywords: int(req.GetMaxKeywords()),
		Language:    req.GetLanguage(),
	})
	if err != nil {
		s.log.Error().Err(err).Msg("ExtractKeywords failed")
		return nil, status.Errorf(codes.Internal, "extract keywords failed: %v", err)
	}

	pbKeywords := make([]*pb.KeywordResult, len(results))
	for i, k := range results {
		pbKeywords[i] = &pb.KeywordResult{
			Keyword:  k.Keyword,
			Weight:   float32(k.Weight),
			Category: k.Category,
		}
	}

	return &pb.ExtractKeywordsResponse{
		Keywords: pbKeywords,
	}, nil
}

// ClassifyContent classifies content into categories
func (s *AIServer) ClassifyContent(ctx context.Context, req *pb.ClassifyContentRequest) (*pb.ClassifyContentResponse, error) {
	s.log.Info().
		Int("text_length", len(req.GetText())).
		Int("categories", len(req.GetCategories())).
		Msg("gRPC ClassifyContent request")

	results, topCategory, confidence, err := s.aiService.ClassifyContent(ctx, &ai.ClassifyContentRequest{
		Text:       req.GetText(),
		Categories: req.GetCategories(),
		Language:   req.GetLanguage(),
	})
	if err != nil {
		s.log.Error().Err(err).Msg("ClassifyContent failed")
		return nil, status.Errorf(codes.Internal, "classify content failed: %v", err)
	}

	pbResults := make([]*pb.ClassificationResult, len(results))
	for i, r := range results {
		pbResults[i] = &pb.ClassificationResult{
			Category: r.Category,
			Score:    r.Score,
		}
	}

	return &pb.ClassifyContentResponse{
		Results:      pbResults,
		TopCategory:  topCategory,
		Confidence:   confidence,
	}, nil
}

// TranslateText translates text to target language
func (s *AIServer) TranslateText(ctx context.Context, req *pb.TranslateTextRequest) (*pb.TranslateTextResponse, error) {
	s.log.Info().
		Int("text_length", len(req.GetText())).
		Str("source", req.GetSourceLanguage()).
		Str("target", req.GetTargetLanguage()).
		Msg("gRPC TranslateText request")

	result, err := s.aiService.TranslateText(ctx, &ai.TranslateRequest{
		Text:           req.GetText(),
		SourceLanguage: req.GetSourceLanguage(),
		TargetLanguage: req.GetTargetLanguage(),
	})
	if err != nil {
		s.log.Error().Err(err).Msg("TranslateText failed")
		return nil, status.Errorf(codes.Internal, "translate text failed: %v", err)
	}

	return &pb.TranslateTextResponse{
		TranslatedText: result.TranslatedText,
		SourceLanguage:  result.SourceLanguage,
		TargetLanguage:  result.TargetLanguage,
		Confidence:      float32(result.Confidence),
	}, nil
}

// ChatCompletion provides a conversational AI response
func (s *AIServer) ChatCompletion(ctx context.Context, req *pb.ChatCompletionRequest) (*pb.ChatCompletionResponse, error) {
	s.log.Info().
		Int("messages", len(req.GetMessages())).
		Str("model", req.GetModel()).
		Int32("max_tokens", req.GetMaxTokens()).
		Msg("gRPC ChatCompletion request")

	// Convert messages
	messages := make([]ai.ChatMessage, len(req.GetMessages()))
	for i, m := range req.GetMessages() {
		messages[i] = ai.ChatMessage{
			Role:    m.GetRole(),
			Content: m.GetContent(),
		}
	}

	result, err := s.aiService.ChatCompletion(ctx, messages, req.GetModel(), int(req.GetMaxTokens()), float64(req.GetTemperature()))
	if err != nil {
		s.log.Error().Err(err).Msg("ChatCompletion failed")
		return nil, status.Errorf(codes.Internal, "chat completion failed: %v", err)
	}

	return &pb.ChatCompletionResponse{
		Content:          result.Content,
		Role:             result.Role,
		Model:            result.Model,
		PromptTokens:     int32(result.PromptTokens),
		CompletionTokens: int32(result.CompletionTokens),
		TotalTokens:      int32(result.TotalTokens),
	}, nil
}

func truncateString(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen] + "..."
}