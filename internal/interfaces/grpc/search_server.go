package grpc

import (
	"context"

	"github.com/searchx/searchx/internal/application/query"
	"github.com/searchx/searchx/internal/domain/search"
	pb "github.com/searchx/searchx/api/proto/search/v1"
	"github.com/rs/zerolog"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// SearchServer implements the gRPC SearchService
type SearchServer struct {
	pb.UnimplementedSearchServiceServer
	queryHandler *query.SearchQueryHandler
	log          zerolog.Logger
}

// NewSearchServer creates a new gRPC search server
func NewSearchServer(queryHandler *query.SearchQueryHandler, log zerolog.Logger) *SearchServer {
	return &SearchServer{
		queryHandler: queryHandler,
		log:          log.With().Str("service", "grpc_search").Logger(),
	}
}

// Search performs a full-text search
func (s *SearchServer) Search(ctx context.Context, req *pb.SearchRequest) (*pb.SearchResponse, error) {
	s.log.Info().
		Str("query", req.GetQuery()).
		Int32("page", req.GetPage()).
		Int32("size", req.GetSize()).
		Msg("gRPC Search request")

	searchQuery := &query.SearchQuery{
		Query:      req.GetQuery(),
		Filters:    req.GetFilters(),
		Sort:       req.GetSort(),
		Page:       int(req.GetPage()),
		Size:       int(req.GetSize()),
		SearchType: req.GetSearchType(),
	}

	result, err := s.queryHandler.HandleSearch(ctx, searchQuery)
	if err != nil {
		s.log.Error().Err(err).Msg("Search failed")
		return nil, status.Errorf(codes.Internal, "search failed: %v", err)
	}

	return convertSearchResult(result), nil
}

// Suggest returns search suggestions
func (s *SearchServer) Suggest(ctx context.Context, req *pb.SuggestRequest) (*pb.SuggestResponse, error) {
	s.log.Debug().
		Str("prefix", req.GetPrefix()).
		Int32("size", req.GetSize()).
		Msg("gRPC Suggest request")

	suggestQuery := &query.SuggestQuery{
		Prefix: req.GetPrefix(),
		Size:   int(req.GetSize()),
	}

	suggestions, err := s.queryHandler.HandleSuggest(ctx, suggestQuery)
	if err != nil {
		s.log.Error().Err(err).Msg("Suggest failed")
		return nil, status.Errorf(codes.Internal, "suggest failed: %v", err)
	}

	pbSuggestions := make([]*pb.Suggestion, len(suggestions))
	for i, s := range suggestions {
		pbSuggestions[i] = &pb.Suggestion{
			Text:  s.Text,
			Score: s.Score,
		}
	}

	return &pb.SuggestResponse{
		Suggestions: pbSuggestions,
	}, nil
}

// VectorSearch performs a vector similarity search
func (s *SearchServer) VectorSearch(ctx context.Context, req *pb.VectorSearchRequest) (*pb.SearchResponse, error) {
	s.log.Info().
		Int("vector_size", len(req.GetVector())).
		Int32("size", req.GetSize()).
		Msg("gRPC VectorSearch request")

	// Vector search would be handled by the search repository
	// For now, return a placeholder response
	return &pb.SearchResponse{
		Total: 0,
		Items: []*pb.SearchResultItem{},
	}, nil
}

// HybridSearch performs a hybrid search
func (s *SearchServer) HybridSearch(ctx context.Context, req *pb.HybridSearchRequest) (*pb.SearchResponse, error) {
	s.log.Info().
		Str("query", req.GetQuery()).
		Int("vector_size", len(req.GetVector())).
		Int32("size", req.GetSize()).
		Msg("gRPC HybridSearch request")

	// Hybrid search would combine text and vector search
	// For now, delegate to regular search
	searchQuery := &query.SearchQuery{
		Query: req.GetQuery(),
		Size:  int(req.GetSize()),
	}

	result, err := s.queryHandler.HandleSearch(ctx, searchQuery)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "hybrid search failed: %v", err)
	}

	return convertSearchResult(result), nil
}

// RecordClick records a click on a search result
func (s *SearchServer) RecordClick(ctx context.Context, req *pb.RecordClickRequest) (*pb.RecordClickResponse, error) {
	s.log.Debug().
		Int64("search_history_id", req.GetSearchHistoryId()).
		Int64("content_id", req.GetContentId()).
		Msg("gRPC RecordClick request")

	// Record click would be handled by the command handler
	return &pb.RecordClickResponse{
		Success: true,
	}, nil
}

// GetSearchHistory returns search history
func (s *SearchServer) GetSearchHistory(ctx context.Context, req *pb.GetSearchHistoryRequest) (*pb.GetSearchHistoryResponse, error) {
	s.log.Debug().
		Int64("user_id", req.GetUserId()).
		Int32("page", req.GetPage()).
		Int32("size", req.GetSize()).
		Msg("gRPC GetSearchHistory request")

	historyQuery := &query.GetSearchHistoryQuery{
		UserID: req.GetUserId(),
		Page:   int(req.GetPage()),
		Size:   int(req.GetSize()),
	}

	history, total, err := s.queryHandler.HandleGetSearchHistory(ctx, historyQuery)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "get search history failed: %v", err)
	}

	pbHistory := make([]*pb.SearchHistoryItem, len(history))
	for i, h := range history {
		pbHistory[i] = &pb.SearchHistoryItem{
			Id:          h.ID,
			Query:       h.Query,
			ResultCount: int32(h.ResultCount),
			ClickCount:  int32(h.ClickCount),
			SearchType:  h.SearchType,
		}
	}

	return &pb.GetSearchHistoryResponse{
		Items: pbHistory,
		Total: total,
		Page:  req.GetPage(),
		Size:  req.GetSize(),
	}, nil
}

// GetHotKeywords returns hot search keywords
func (s *SearchServer) GetHotKeywords(ctx context.Context, req *pb.GetHotKeywordsRequest) (*pb.GetHotKeywordsResponse, error) {
	s.log.Debug().
		Str("period", req.GetPeriod()).
		Int32("limit", req.GetLimit()).
		Msg("gRPC GetHotKeywords request")

	hotQuery := &query.GetHotKeywordsQuery{
		Period: req.GetPeriod(),
		Limit:  int(req.GetLimit()),
	}

	keywords, err := s.queryHandler.HandleGetHotKeywords(ctx, hotQuery)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "get hot keywords failed: %v", err)
	}

	pbKeywords := make([]*pb.HotKeyword, len(keywords))
	for i, k := range keywords {
		pbKeywords[i] = &pb.HotKeyword{
			Keyword:     k.Keyword,
			SearchCount: k.SearchCount,
			TrendScore:  k.TrendScore,
			Rank:        int32(k.Rank),
		}
	}

	return &pb.GetHotKeywordsResponse{
		Keywords: pbKeywords,
	}, nil
}

// convertSearchResult converts domain search result to protobuf response
func convertSearchResult(result *search.SearchResult) *pb.SearchResponse {
	items := make([]*pb.SearchResultItem, len(result.Items))
	for i, item := range result.Items {
		pbItem := &pb.SearchResultItem{
			Id:          item.ID,
			Uuid:        item.UUID,
			Title:       item.Title,
			Summary:     item.Summary,
			ContentType: item.ContentType,
			Author: &pb.Author{
				Id:     item.Author.ID,
				Name:   item.Author.Name,
				Avatar: item.Author.Avatar,
			},
			Tags:       item.Tags,
			SourceUrl:  item.SourceURL,
			Image:      item.Image,
			ViewCount:  item.ViewCount,
			LikeCount:  item.LikeCount,
			Score:      item.Score,
		}

		if item.Category != nil {
			pbItem.Category = &pb.Category{
				Id:   item.Category.ID,
				Name: item.Category.Name,
				Path: item.Category.Path,
			}
		}

		if item.Highlights != nil {
			pbHighlights := make(map[string]*pb.HighlightList)
			for field, fragments := range item.Highlights {
				pbHighlights[field] = &pb.HighlightList{
					Fragments: fragments,
				}
			}
			pbItem.Highlights = pbHighlights
		}

		items[i] = pbItem
	}

	return &pb.SearchResponse{
		Total:       result.Total,
		Items:       items,
		Page:        int32(result.Page),
		Size:        int32(result.Size),
		Took:        result.Took,
		Suggestions: result.Suggestions,
	}
}