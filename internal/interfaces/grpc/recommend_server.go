package grpc

import (
	"context"
	"time"

	"github.com/searchx/searchx/internal/domain/recommend"
	pb "github.com/searchx/searchx/api/proto/recommend/v1"
	"github.com/rs/zerolog"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// RecommendServer implements the gRPC RecommendService
type RecommendServer struct {
	pb.UnimplementedRecommendServiceServer
	recommendService recommend.RecommendationService
	log              zerolog.Logger
}

// NewRecommendServer creates a new gRPC recommend server
func NewRecommendServer(recommendService recommend.RecommendationService, log zerolog.Logger) *RecommendServer {
	return &RecommendServer{
		recommendService: recommendService,
		log:              log.With().Str("service", "grpc_recommend").Logger(),
	}
}

// GetHotContents returns hot/trending contents
func (s *RecommendServer) GetHotContents(ctx context.Context, req *pb.GetHotContentsRequest) (*pb.GetHotContentsResponse, error) {
	s.log.Info().
		Int32("limit", req.GetLimit()).
		Str("period", req.GetPeriod()).
		Msg("gRPC GetHotContents request")

	recommendReq := &recommend.RecommendationRequest{
		Limit:       int(req.GetLimit()),
		ContentType: req.GetContentType(),
		Strategy:    req.GetPeriod(),
	}

	result, err := s.recommendService.GetHotContents(ctx, recommendReq)
	if err != nil {
		s.log.Error().Err(err).Msg("GetHotContents failed")
		return nil, status.Errorf(codes.Internal, "get hot contents failed: %v", err)
	}

	return convertHotContentsResult(result), nil
}

// GetPersonalizedContents returns personalized recommendations
func (s *RecommendServer) GetPersonalizedContents(ctx context.Context, req *pb.GetPersonalizedContentsRequest) (*pb.GetPersonalizedContentsResponse, error) {
	s.log.Info().
		Int64("user_id", req.GetUserId()).
		Int32("limit", req.GetLimit()).
		Msg("gRPC GetPersonalizedContents request")

	recommendReq := &recommend.RecommendationRequest{
		UserID:      req.GetUserId(),
		Limit:       int(req.GetLimit()),
		ContentType: req.GetContentType(),
		ExcludeIDs:  req.GetExcludeIds(),
	}

	result, err := s.recommendService.GetPersonalizedContents(ctx, recommendReq)
	if err != nil {
		s.log.Error().Err(err).Msg("GetPersonalizedContents failed")
		return nil, status.Errorf(codes.Internal, "get personalized contents failed: %v", err)
	}

	return convertPersonalizedContentsResult(result), nil
}

// GetRelatedContents returns related/similar contents
func (s *RecommendServer) GetRelatedContents(ctx context.Context, req *pb.GetRelatedContentsRequest) (*pb.GetRelatedContentsResponse, error) {
	s.log.Info().
		Int64("content_id", req.GetContentId()).
		Int32("limit", req.GetLimit()).
		Str("strategy", req.GetStrategy()).
		Msg("gRPC GetRelatedContents request")

	result, err := s.recommendService.GetRelatedContents(ctx, req.GetContentId(), req.GetStrategy(), int(req.GetLimit()))
	if err != nil {
		s.log.Error().Err(err).Msg("GetRelatedContents failed")
		return nil, status.Errorf(codes.Internal, "get related contents failed: %v", err)
	}

	return convertRelatedContentsResult(result), nil
}

// GetSimilarUsers returns similar users for collaborative filtering
func (s *RecommendServer) GetSimilarUsers(ctx context.Context, req *pb.GetSimilarUsersRequest) (*pb.GetSimilarUsersResponse, error) {
	s.log.Info().
		Int64("user_id", req.GetUserId()).
		Int32("limit", req.GetLimit()).
		Msg("gRPC GetSimilarUsers request")

	users, err := s.recommendService.GetSimilarUsers(ctx, req.GetUserId(), int(req.GetLimit()))
	if err != nil {
		s.log.Error().Err(err).Msg("GetSimilarUsers failed")
		return nil, status.Errorf(codes.Internal, "get similar users failed: %v", err)
	}

	pbUsers := make([]*pb.SimilarUser, len(users))
	for i, u := range users {
		pbUsers[i] = &pb.SimilarUser{
			UserId:     u.UserID,
			Nickname:   u.Nickname,
			Avatar:     u.Avatar,
			Similarity: u.Similarity,
		}
	}

	return &pb.GetSimilarUsersResponse{
		Users: pbUsers,
	}, nil
}

// RecordInteraction records a user interaction for recommendation
func (s *RecommendServer) RecordInteraction(ctx context.Context, req *pb.RecordInteractionRequest) (*pb.RecordInteractionResponse, error) {
	s.log.Debug().
		Int64("user_id", req.GetUserId()).
		Int64("content_id", req.GetContentId()).
		Str("interaction_type", req.GetInteractionType()).
		Msg("gRPC RecordInteraction request")

	interaction := &recommend.UserInteraction{
		UserID:          req.GetUserId(),
		ContentID:       req.GetContentId(),
		InteractionType: req.GetInteractionType(),
		Duration:        int(req.GetDuration()),
		Metadata:        req.GetMetadata(),
		CreatedAt:       time.Now(),
	}

	if err := s.recommendService.RecordInteraction(ctx, interaction); err != nil {
		s.log.Error().Err(err).Msg("RecordInteraction failed")
		return nil, status.Errorf(codes.Internal, "record interaction failed: %v", err)
	}

	return &pb.RecordInteractionResponse{
		Success: true,
	}, nil
}

// TrainModel triggers recommendation model training
func (s *RecommendServer) TrainModel(ctx context.Context, req *pb.TrainModelRequest) (*pb.TrainModelResponse, error) {
	s.log.Info().
		Str("model_type", req.GetModelType()).
		Msg("gRPC TrainModel request")

	var dataFrom, dataTo string
	if req.GetDataFrom() != nil {
		dataFrom = req.GetDataFrom().AsTime().Format(time.RFC3339)
	}
	if req.GetDataTo() != nil {
		dataTo = req.GetDataTo().AsTime().Format(time.RFC3339)
	}

	jobID, err := s.recommendService.TrainModel(ctx, req.GetModelType(), dataFrom, dataTo)
	if err != nil {
		s.log.Error().Err(err).Msg("TrainModel failed")
		return nil, status.Errorf(codes.Internal, "train model failed: %v", err)
	}

	return &pb.TrainModelResponse{
		Success: true,
		JobId:   jobID,
	}, nil
}

// convertHotContentsResult converts domain result to protobuf response
func convertHotContentsResult(result *recommend.RecommendationResult) *pb.GetHotContentsResponse {
	items := make([]*pb.RecommendedContent, len(result.Items))
	for i, item := range result.Items {
		items[i] = &pb.RecommendedContent{
			ContentId:   item.ContentID,
			Title:       item.Title,
			Summary:     item.Summary,
			ContentType: item.ContentType,
			Image:       item.Image,
			AuthorName:  item.AuthorName,
			Score:       item.Score,
			Reason:      item.Reason,
			PublishedAt: timestamppb.New(item.PublishedAt),
		}
	}

	return &pb.GetHotContentsResponse{
		Items: items,
	}
}

// convertPersonalizedContentsResult converts domain result to protobuf response
func convertPersonalizedContentsResult(result *recommend.RecommendationResult) *pb.GetPersonalizedContentsResponse {
	items := make([]*pb.RecommendedContent, len(result.Items))
	for i, item := range result.Items {
		items[i] = &pb.RecommendedContent{
			ContentId:   item.ContentID,
			Title:       item.Title,
			Summary:     item.Summary,
			ContentType: item.ContentType,
			Image:       item.Image,
			AuthorName:  item.AuthorName,
			Score:       item.Score,
			Reason:      item.Reason,
			PublishedAt: timestamppb.New(item.PublishedAt),
		}
	}

	return &pb.GetPersonalizedContentsResponse{
		Items: items,
	}
}

// convertRelatedContentsResult converts domain result to protobuf response
func convertRelatedContentsResult(result *recommend.RecommendationResult) *pb.GetRelatedContentsResponse {
	items := make([]*pb.RecommendedContent, len(result.Items))
	for i, item := range result.Items {
		items[i] = &pb.RecommendedContent{
			ContentId:   item.ContentID,
			Title:       item.Title,
			Summary:     item.Summary,
			ContentType: item.ContentType,
			Image:       item.Image,
			AuthorName:  item.AuthorName,
			Score:       item.Score,
			Reason:      item.Reason,
			PublishedAt: timestamppb.New(item.PublishedAt),
		}
	}

	return &pb.GetRelatedContentsResponse{
		Items: items,
	}
}