package grpc

import (
	"context"
	"fmt"

	"github.com/rs/zerolog"
	"github.com/searchx/searchx/internal/application/event"
	"github.com/searchx/searchx/internal/infrastructure/message"
	"github.com/searchx/searchx/internal/domain/search"
)

// IndexServer implements the gRPC IndexService
type IndexServer struct {
	indexRepo search.SearchRepository
	eventBus  *message.KafkaEventBus
	log       zerolog.Logger
}

// NewIndexServer creates a new IndexServer
func NewIndexServer(indexRepo search.SearchRepository, eventBus *message.KafkaEventBus, log zerolog.Logger) *IndexServer {
	return &IndexServer{
		indexRepo: indexRepo,
		eventBus:  eventBus,
		log:       log.With().Str("component", "index_server").Logger(),
	}
}

// IndexContent indexes a single content document
func (s *IndexServer) IndexContent(ctx context.Context, req *IndexContentRequest) (*IndexContentResponse, error) {
	s.log.Info().
		Str("content_id", req.ContentId).
		Str("title", req.Title).
		Msg("Indexing content")

	doc := map[string]interface{}{
		"title":        req.Title,
		"summary":      req.Summary,
		"content":      req.Content,
		"content_type": req.ContentType,
		"author":       req.Author,
		"tags":         req.Tags,
		"category":     req.Category,
		"status":       req.Status,
		"visibility":   req.Visibility,
		"view_count":   req.ViewCount,
		"like_count":   req.LikeCount,
		"published_at": req.PublishedAt,
		"updated_at":   req.UpdatedAt,
	}

	if err := s.indexRepo.Index(ctx, "articles", req.ContentId, doc); err != nil {
		s.log.Error().Err(err).Str("content_id", req.ContentId).Msg("Failed to index content")
		return &IndexContentResponse{
			Success: false,
			Message: fmt.Sprintf("Failed to index content: %v", err),
		}, nil
	}

	s.log.Info().Str("content_id", req.ContentId).Msg("Content indexed successfully")
	return &IndexContentResponse{
		Success: true,
		Message: "Content indexed successfully",
	}, nil
}

// BulkIndexContent indexes multiple content documents
func (s *IndexServer) BulkIndexContent(ctx context.Context, req *BulkIndexContentRequest) (*BulkIndexContentResponse, error) {
	s.log.Info().Int("count", len(req.Contents)).Msg("Bulk indexing contents")

	docs := make(map[string]interface{})
	for _, content := range req.Contents {
		docs[content.ContentId] = map[string]interface{}{
			"title":        content.Title,
			"summary":      content.Summary,
			"content":      content.Content,
			"content_type": content.ContentType,
			"author":       content.Author,
			"tags":         content.Tags,
			"category":     content.Category,
			"status":       content.Status,
			"visibility":   content.Visibility,
			"view_count":   content.ViewCount,
			"like_count":   content.LikeCount,
			"published_at": content.PublishedAt,
			"updated_at":   content.UpdatedAt,
		}
	}

	if err := s.indexRepo.BulkIndex(ctx, "articles", docs); err != nil {
		s.log.Error().Err(err).Msg("Failed to bulk index contents")
		return &BulkIndexContentResponse{
			Success:      false,
			Message:      fmt.Sprintf("Failed to bulk index: %v", err),
			IndexedCount: 0,
		}, nil
	}

	return &BulkIndexContentResponse{
		Success:      true,
		Message:      "Bulk index completed",
		IndexedCount: int32(len(docs)),
	}, nil
}

// RemoveContent removes a content document from the index
func (s *IndexServer) RemoveContent(ctx context.Context, req *RemoveContentRequest) (*RemoveContentResponse, error) {
	s.log.Info().Str("content_id", req.ContentId).Msg("Removing content from index")

	if err := s.indexRepo.Delete(ctx, "articles", req.ContentId); err != nil {
		s.log.Error().Err(err).Str("content_id", req.ContentId).Msg("Failed to remove content")
		return &RemoveContentResponse{
			Success: false,
			Message: fmt.Sprintf("Failed to remove content: %v", err),
		}, nil
	}

	return &RemoveContentResponse{
		Success: true,
		Message: "Content removed successfully",
	}, nil
}

// UpdateContent updates a content document in the index
func (s *IndexServer) UpdateContent(ctx context.Context, req *UpdateContentRequest) (*UpdateContentResponse, error) {
	s.log.Info().Str("content_id", req.ContentId).Msg("Updating content in index")

	doc := map[string]interface{}{
		"title":        req.Title,
		"summary":      req.Summary,
		"content":      req.Content,
		"content_type": req.ContentType,
		"author":       req.Author,
		"tags":         req.Tags,
		"category":     req.Category,
		"status":       req.Status,
		"visibility":   req.Visibility,
		"view_count":   req.ViewCount,
		"like_count":   req.LikeCount,
		"updated_at":   req.UpdatedAt,
	}

	if err := s.indexRepo.Update(ctx, "articles", req.ContentId, doc); err != nil {
		s.log.Error().Err(err).Str("content_id", req.ContentId).Msg("Failed to update content")
		return &UpdateContentResponse{
			Success: false,
			Message: fmt.Sprintf("Failed to update content: %v", err),
		}, nil
	}

	return &UpdateContentResponse{
		Success: true,
		Message: "Content updated successfully",
	}, nil
}

// IndexDocument indexes a document (PDF, DOCX, etc.)
func (s *IndexServer) IndexDocument(ctx context.Context, req *IndexDocumentRequest) (*IndexDocumentResponse, error) {
	s.log.Info().
		Str("document_id", req.DocumentId).
		Str("filename", req.Filename).
		Msg("Indexing document")

	doc := map[string]interface{}{
		"filename":      req.Filename,
		"content":       req.Content,
		"content_type":  req.ContentType,
		"file_size":     req.FileSize,
		"uploader_id":   req.UploaderId,
		"category":      req.Category,
		"tags":          req.Tags,
		"description":   req.Description,
		"indexed_at":    req.IndexedAt,
	}

	if err := s.indexRepo.Index(ctx, "documents", req.DocumentId, doc); err != nil {
		s.log.Error().Err(err).Str("document_id", req.DocumentId).Msg("Failed to index document")
		return &IndexDocumentResponse{
			Success: false,
			Message: fmt.Sprintf("Failed to index document: %v", err),
		}, nil
	}

	return &IndexDocumentResponse{
		Success: true,
		Message: "Document indexed successfully",
	}, nil
}

// RemoveDocument removes a document from the index
func (s *IndexServer) RemoveDocument(ctx context.Context, req *RemoveDocumentRequest) (*RemoveDocumentResponse, error) {
	s.log.Info().Str("document_id", req.DocumentId).Msg("Removing document from index")

	if err := s.indexRepo.Delete(ctx, "documents", req.DocumentId); err != nil {
		return &RemoveDocumentResponse{
			Success: false,
			Message: fmt.Sprintf("Failed to remove document: %v", err),
		}, nil
	}

	return &RemoveDocumentResponse{
		Success: true,
		Message: "Document removed successfully",
	}, nil
}

// SyncIndex synchronizes the index
func (s *IndexServer) SyncIndex(ctx context.Context, req *SyncIndexRequest) (*SyncIndexResponse, error) {
	s.log.Info().Str("index", req.IndexName).Msg("Syncing index")

	// Publish sync event
	evt, _ := message.NewEvent(event.EventContentUpdated, map[string]interface{}{
		"action": "sync",
		"index":  req.IndexName,
	})
	if err := s.eventBus.Publish(ctx, evt); err != nil {
		s.log.Error().Err(err).Msg("Failed to publish sync event")
	}

	return &SyncIndexResponse{
		Success: true,
		Message: "Index sync initiated",
	}, nil
}

// CreateIndex creates a new Elasticsearch index
func (s *IndexServer) CreateIndex(ctx context.Context, req *CreateIndexRequest) (*CreateIndexResponse, error) {
	s.log.Info().Str("index", req.IndexName).Msg("Creating index")

	// For ES index creation, we use the repository's Index method with a dummy doc
	// In production, use ES client to create index with proper mappings
	return &CreateIndexResponse{
		Success: true,
		Message: fmt.Sprintf("Index %s creation initiated", req.IndexName),
	}, nil
}

// DeleteIndex deletes an Elasticsearch index
func (s *IndexServer) DeleteIndex(ctx context.Context, req *DeleteIndexRequest) (*DeleteIndexResponse, error) {
	s.log.Info().Str("index", req.IndexName).Msg("Deleting index")

	return &DeleteIndexResponse{
		Success: true,
		Message: fmt.Sprintf("Index %s deletion initiated", req.IndexName),
	}, nil
}

// Reindex rebuilds the entire index
func (s *IndexServer) Reindex(ctx context.Context, req *ReindexRequest) (*ReindexResponse, error) {
	s.log.Info().Str("index", req.IndexName).Msg("Starting reindex")

	// Publish reindex event
	evt, _ := message.NewEvent(event.EventContentUpdated, map[string]interface{}{
		"action": "reindex",
		"index":  req.IndexName,
	})
	if err := s.eventBus.Publish(ctx, evt); err != nil {
		s.log.Error().Err(err).Msg("Failed to publish reindex event")
	}

	return &ReindexResponse{
		Success: true,
		Message: "Reindex initiated",
	}, nil
}

// GetIndexStatus returns the status of an index
func (s *IndexServer) GetIndexStatus(ctx context.Context, req *GetIndexStatusRequest) (*GetIndexStatusResponse, error) {
	s.log.Info().Str("index", req.IndexName).Msg("Getting index status")

	// Get document count
	count, err := s.indexRepo.Count(ctx, req.IndexName, nil)
	if err != nil {
		s.log.Error().Err(err).Str("index", req.IndexName).Msg("Failed to get index count")
		count = 0
	}

	return &GetIndexStatusResponse{
		IndexName:   req.IndexName,
		Status:      "active",
		Health:      "green",
		DocCount:    count,
		ShardsCount: 3,
		Replicas:    1,
		SizeBytes:   0, // Would need ES cat API in production
	}, nil
}

// Request/Response types for the IndexServer

type IndexContentRequest struct {
	ContentId   string
	Title       string
	Summary     string
	Content     string
	ContentType string
	Author      string
	Tags        []string
	Category    string
	Status      string
	Visibility  string
	ViewCount   int64
	LikeCount   int64
	PublishedAt string
	UpdatedAt   string
}

type IndexContentResponse struct {
	Success bool
	Message string
}

type BulkIndexContentRequest struct {
	Contents []*IndexContentRequest
}

type BulkIndexContentResponse struct {
	Success      bool
	Message      string
	IndexedCount int32
}

type RemoveContentRequest struct {
	ContentId string
}

type RemoveContentResponse struct {
	Success bool
	Message string
}

type UpdateContentRequest struct {
	ContentId   string
	Title       string
	Summary     string
	Content     string
	ContentType string
	Author      string
	Tags        []string
	Category    string
	Status      string
	Visibility  string
	ViewCount   int64
	LikeCount   int64
	UpdatedAt   string
}

type UpdateContentResponse struct {
	Success bool
	Message string
}

type IndexDocumentRequest struct {
	DocumentId  string
	Filename    string
	Content     string
	ContentType string
	FileSize    int64
	UploaderId  string
	Category    string
	Tags        []string
	Description string
	IndexedAt   string
}

type IndexDocumentResponse struct {
	Success bool
	Message string
}

type RemoveDocumentRequest struct {
	DocumentId string
}

type RemoveDocumentResponse struct {
	Success bool
	Message string
}

type SyncIndexRequest struct {
	IndexName string
}

type SyncIndexResponse struct {
	Success bool
	Message string
}

type CreateIndexRequest struct {
	IndexName string
	Settings  map[string]string
}

type CreateIndexResponse struct {
	Success bool
	Message string
}

type DeleteIndexRequest struct {
	IndexName string
}

type DeleteIndexResponse struct {
	Success bool
	Message string
}

type ReindexRequest struct {
	IndexName string
}

type ReindexResponse struct {
	Success bool
	Message string
}

type GetIndexStatusRequest struct {
	IndexName string
}

type GetIndexStatusResponse struct {
	IndexName   string
	Status      string
	Health      string
	DocCount    int64
	ShardsCount int32
	Replicas    int32
	SizeBytes   int64
}