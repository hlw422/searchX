package event

import (
	"context"
	"encoding/json"

	"github.com/searchx/searchx/internal/domain/search"
	"github.com/rs/zerolog"
)

// EventType represents the type of event
type EventType string

const (
	EventContentCreated   EventType = "content.created"
	EventContentUpdated   EventType = "content.updated"
	EventContentDeleted   EventType = "content.deleted"
	EventContentPublished EventType = "content.published"
	EventUserRegistered   EventType = "user.registered"
	EventUserLoggedIn     EventType = "user.logged_in"
	EventSearchPerformed  EventType = "search.performed"
	EventSearchClicked    EventType = "search.clicked"
	EventDocumentUploaded EventType = "document.uploaded"
	EventCrawlStarted     EventType = "crawl.started"
	EventCrawlCompleted   EventType = "crawl.completed"
)

// Event represents a domain event
type Event struct {
	ID      string          `json:"id"`
	Type    EventType       `json:"type"`
	Payload json.RawMessage `json:"payload"`
	Time    int64           `json:"time"`
}

// EventHandler defines the interface for handling events
type EventHandler interface {
	Handle(ctx context.Context, event *Event) error
	EventType() EventType
}

// EventBus defines the interface for event publishing and subscribing
type EventBus interface {
	Publish(ctx context.Context, event *Event) error
	Subscribe(eventType EventType, handler EventHandler) error
}

// ContentEvent represents the payload for content events
type ContentEvent struct {
	ContentID   string            `json:"content_id"`
	Title       string            `json:"title"`
	Summary     string            `json:"summary"`
	Content     string            `json:"content"`
	ContentType string            `json:"content_type"`
	Author      string            `json:"author"`
	Tags        []string          `json:"tags"`
	Category    string            `json:"category"`
	Status      string            `json:"status"`
	Visibility  string            `json:"visibility"`
	ViewCount   int64             `json:"view_count"`
	LikeCount   int64             `json:"like_count"`
	PublishedAt string            `json:"published_at"`
	UpdatedAt   string            `json:"updated_at"`
	SourceURL   string            `json:"source_url"`
	Image       string            `json:"image"`
	Extra       map[string]string `json:"extra"`
}

// DocumentEvent represents the payload for document events
type DocumentEvent struct {
	DocumentID  string   `json:"document_id"`
	Filename    string   `json:"filename"`
	Content     string   `json:"content"`
	ContentType string   `json:"content_type"`
	FileSize    int64    `json:"file_size"`
	UploaderID  string   `json:"uploader_id"`
	Category    string   `json:"category"`
	Tags        []string `json:"tags"`
	Description string   `json:"description"`
}

// ContentEventHandler handles content-related events
type ContentEventHandler struct {
	searchRepo search.SearchRepository
	log        zerolog.Logger
}

// NewContentEventHandler creates a new content event handler
func NewContentEventHandler(log zerolog.Logger) *ContentEventHandler {
	return &ContentEventHandler{
		log: log.With().Str("handler", "content_event").Logger(),
	}
}

// WithSearchRepository sets the search repository for the handler
func (h *ContentEventHandler) WithSearchRepository(repo search.SearchRepository) *ContentEventHandler {
	h.searchRepo = repo
	return h
}

// EventType returns the event type this handler handles
func (h *ContentEventHandler) EventType() EventType {
	return EventContentCreated
}

// Handle handles content events
func (h *ContentEventHandler) Handle(ctx context.Context, event *Event) error {
	h.log.Info().
		Str("event_id", event.ID).
		Str("event_type", string(event.Type)).
		Msg("Handling content event")

	switch event.Type {
	case EventContentCreated:
		return h.handleContentCreated(ctx, event)
	case EventContentUpdated:
		return h.handleContentUpdated(ctx, event)
	case EventContentDeleted:
		return h.handleContentDeleted(ctx, event)
	case EventContentPublished:
		return h.handleContentPublished(ctx, event)
	default:
		h.log.Warn().Str("event_type", string(event.Type)).Msg("Unknown content event type")
		return nil
	}
}

func (h *ContentEventHandler) handleContentCreated(ctx context.Context, evt *Event) error {
	h.log.Info().Msg("Processing content created event")

	var content ContentEvent
	if err := json.Unmarshal(evt.Payload, &content); err != nil {
		h.log.Error().Err(err).Msg("Failed to unmarshal content event payload")
		return err
	}

	if h.searchRepo == nil {
		h.log.Warn().Msg("Search repository not available, skipping indexing")
		return nil
	}

	// Index content to Elasticsearch
	doc := map[string]interface{}{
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
		"source_url":   content.SourceURL,
		"image":        content.Image,
	}

	if err := h.searchRepo.Index(ctx, "articles", content.ContentID, doc); err != nil {
		h.log.Error().Err(err).Str("content_id", content.ContentID).Msg("Failed to index content")
		return err
	}

	h.log.Info().Str("content_id", content.ContentID).Msg("Content indexed successfully")
	return nil
}

func (h *ContentEventHandler) handleContentUpdated(ctx context.Context, evt *Event) error {
	h.log.Info().Msg("Processing content updated event")

	var content ContentEvent
	if err := json.Unmarshal(evt.Payload, &content); err != nil {
		h.log.Error().Err(err).Msg("Failed to unmarshal content event payload")
		return err
	}

	if h.searchRepo == nil {
		h.log.Warn().Msg("Search repository not available, skipping update")
		return nil
	}

	// Update content in Elasticsearch
	doc := map[string]interface{}{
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
		"updated_at":   content.UpdatedAt,
		"source_url":   content.SourceURL,
		"image":        content.Image,
	}

	if err := h.searchRepo.Update(ctx, "articles", content.ContentID, doc); err != nil {
		h.log.Error().Err(err).Str("content_id", content.ContentID).Msg("Failed to update content index")
		return err
	}

	h.log.Info().Str("content_id", content.ContentID).Msg("Content index updated successfully")
	return nil
}

func (h *ContentEventHandler) handleContentDeleted(ctx context.Context, evt *Event) error {
	h.log.Info().Msg("Processing content deleted event")

	var content ContentEvent
	if err := json.Unmarshal(evt.Payload, &content); err != nil {
		h.log.Error().Err(err).Msg("Failed to unmarshal content event payload")
		return err
	}

	if h.searchRepo == nil {
		h.log.Warn().Msg("Search repository not available, skipping deletion")
		return nil
	}

	// Delete content from Elasticsearch
	if err := h.searchRepo.Delete(ctx, "articles", content.ContentID); err != nil {
		h.log.Error().Err(err).Str("content_id", content.ContentID).Msg("Failed to delete content from index")
		return err
	}

	h.log.Info().Str("content_id", content.ContentID).Msg("Content removed from index successfully")
	return nil
}

func (h *ContentEventHandler) handleContentPublished(ctx context.Context, evt *Event) error {
	h.log.Info().Msg("Processing content published event")

	var content ContentEvent
	if err := json.Unmarshal(evt.Payload, &content); err != nil {
		h.log.Error().Err(err).Msg("Failed to unmarshal content event payload")
		return err
	}

	if h.searchRepo == nil {
		h.log.Warn().Msg("Search repository not available, skipping indexing")
		return nil
	}

	// Index published content (same as created but with published status)
	doc := map[string]interface{}{
		"title":        content.Title,
		"summary":      content.Summary,
		"content":      content.Content,
		"content_type": content.ContentType,
		"author":       content.Author,
		"tags":         content.Tags,
		"category":     content.Category,
		"status":       "published",
		"visibility":   content.Visibility,
		"view_count":   content.ViewCount,
		"like_count":   content.LikeCount,
		"published_at": content.PublishedAt,
		"updated_at":   content.UpdatedAt,
		"source_url":   content.SourceURL,
		"image":        content.Image,
	}

	if err := h.searchRepo.Index(ctx, "articles", content.ContentID, doc); err != nil {
		h.log.Error().Err(err).Str("content_id", content.ContentID).Msg("Failed to index published content")
		return err
	}

	h.log.Info().Str("content_id", content.ContentID).Msg("Published content indexed successfully")
	return nil
}

// UserEventHandler handles user-related events
type UserEventHandler struct {
	log zerolog.Logger
}

// NewUserEventHandler creates a new user event handler
func NewUserEventHandler(log zerolog.Logger) *UserEventHandler {
	return &UserEventHandler{
		log: log.With().Str("handler", "user_event").Logger(),
	}
}

// EventType returns the event type this handler handles
func (h *UserEventHandler) EventType() EventType {
	return EventUserRegistered
}

// Handle handles user events
func (h *UserEventHandler) Handle(ctx context.Context, event *Event) error {
	h.log.Info().
		Str("event_id", event.ID).
		Str("event_type", string(event.Type)).
		Msg("Handling user event")

	switch event.Type {
	case EventUserRegistered:
		return h.handleUserRegistered(ctx, event)
	case EventUserLoggedIn:
		return h.handleUserLoggedIn(ctx, event)
	default:
		return nil
	}
}

func (h *UserEventHandler) handleUserRegistered(ctx context.Context, event *Event) error {
	h.log.Info().Msg("Processing user registered event")
	// Track user registration analytics
	// In production: send welcome notification, initialize user preferences
	return nil
}

func (h *UserEventHandler) handleUserLoggedIn(ctx context.Context, event *Event) error {
	h.log.Info().Msg("Processing user logged in event")
	// Update login stats, track session
	return nil
}

// SearchEventHandler handles search-related events
type SearchEventHandler struct {
	log zerolog.Logger
}

// NewSearchEventHandler creates a new search event handler
func NewSearchEventHandler(log zerolog.Logger) *SearchEventHandler {
	return &SearchEventHandler{
		log: log.With().Str("handler", "search_event").Logger(),
	}
}

// EventType returns the event type this handler handles
func (h *SearchEventHandler) EventType() EventType {
	return EventSearchPerformed
}

// Handle handles search events
func (h *SearchEventHandler) Handle(ctx context.Context, event *Event) error {
	h.log.Info().
		Str("event_id", event.ID).
		Str("event_type", string(event.Type)).
		Msg("Handling search event")

	switch event.Type {
	case EventSearchPerformed:
		return h.handleSearchPerformed(ctx, event)
	case EventSearchClicked:
		return h.handleSearchClicked(ctx, event)
	default:
		return nil
	}
}

func (h *SearchEventHandler) handleSearchPerformed(ctx context.Context, event *Event) error {
	h.log.Info().Msg("Processing search performed event")
	// Record analytics, update hot keywords
	// In production: store to analytics database
	return nil
}

func (h *SearchEventHandler) handleSearchClicked(ctx context.Context, event *Event) error {
	h.log.Info().Msg("Processing search clicked event")
	// Update click stats, improve ranking
	// In production: store click event for ranking model
	return nil
}

// DocumentEventHandler handles document-related events
type DocumentEventHandler struct {
	searchRepo search.SearchRepository
	log        zerolog.Logger
}

// NewDocumentEventHandler creates a new document event handler
func NewDocumentEventHandler(log zerolog.Logger) *DocumentEventHandler {
	return &DocumentEventHandler{
		log: log.With().Str("handler", "document_event").Logger(),
	}
}

// WithSearchRepository sets the search repository for the handler
func (h *DocumentEventHandler) WithSearchRepository(repo search.SearchRepository) *DocumentEventHandler {
	h.searchRepo = repo
	return h
}

// EventType returns the event type this handler handles
func (h *DocumentEventHandler) EventType() EventType {
	return EventDocumentUploaded
}

// Handle handles document events
func (h *DocumentEventHandler) Handle(ctx context.Context, event *Event) error {
	h.log.Info().
		Str("event_id", event.ID).
		Str("event_type", string(event.Type)).
		Msg("Handling document event")

	switch event.Type {
	case EventDocumentUploaded:
		return h.handleDocumentUploaded(ctx, event)
	case EventCrawlStarted:
		return h.handleCrawlStarted(ctx, event)
	case EventCrawlCompleted:
		return h.handleCrawlCompleted(ctx, event)
	default:
		return nil
	}
}

func (h *DocumentEventHandler) handleDocumentUploaded(ctx context.Context, evt *Event) error {
	h.log.Info().Msg("Processing document uploaded event")

	var doc DocumentEvent
	if err := json.Unmarshal(evt.Payload, &doc); err != nil {
		h.log.Error().Err(err).Msg("Failed to unmarshal document event payload")
		return err
	}

	if h.searchRepo == nil {
		h.log.Warn().Msg("Search repository not available, skipping document indexing")
		return nil
	}

	// Index document to Elasticsearch
	indexDoc := map[string]interface{}{
		"filename":      doc.Filename,
		"content":       doc.Content,
		"content_type":  doc.ContentType,
		"file_size":     doc.FileSize,
		"uploader_id":   doc.UploaderID,
		"category":      doc.Category,
		"tags":          doc.Tags,
		"description":   doc.Description,
	}

	if err := h.searchRepo.Index(ctx, "documents", doc.DocumentID, indexDoc); err != nil {
		h.log.Error().Err(err).Str("document_id", doc.DocumentID).Msg("Failed to index document")
		return err
	}

	h.log.Info().Str("document_id", doc.DocumentID).Msg("Document indexed successfully")
	return nil
}

func (h *DocumentEventHandler) handleCrawlStarted(ctx context.Context, event *Event) error {
	h.log.Info().Msg("Processing crawl started event")
	// Track crawl task start in analytics
	return nil
}

func (h *DocumentEventHandler) handleCrawlCompleted(ctx context.Context, event *Event) error {
	h.log.Info().Msg("Processing crawl completed event")
	// Trigger reindex for crawled pages
	return nil
}
