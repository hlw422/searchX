package command

import (
	"context"
	"fmt"
	"time"

	"github.com/searchx/searchx/internal/domain/content"
	"github.com/searchx/searchx/internal/domain/search"
	"github.com/rs/zerolog"
)

// CreateContentCommand represents a command to create content
type CreateContentCommand struct {
	Title         string   `json:"title" binding:"required"`
	Summary       string   `json:"summary"`
	Content       string   `json:"content" binding:"required"`
	ContentType   string   `json:"content_type" binding:"required"`
	Status        string   `json:"status"`
	Visibility    string   `json:"visibility"`
	AuthorID      int64    `json:"author_id" binding:"required"`
	CategoryID    *int64   `json:"category_id"`
	Tags          []string `json:"tags"`
	FeaturedImage string   `json:"featured_image"`
	SourceURL     string   `json:"source_url"`
	SourceType    string   `json:"source_type"`
	IsFeatured    bool     `json:"is_featured"`
	IsSticky      bool     `json:"is_sticky"`
}

// UpdateContentCommand represents a command to update content
type UpdateContentCommand struct {
	ID            int64    `json:"id" binding:"required"`
	Title         string   `json:"title"`
	Summary       string   `json:"summary"`
	Content       string   `json:"content"`
	Status        string   `json:"status"`
	Visibility    string   `json:"visibility"`
	CategoryID    *int64   `json:"category_id"`
	Tags          []string `json:"tags"`
	FeaturedImage string   `json:"featured_image"`
	IsFeatured    bool     `json:"is_featured"`
	IsSticky      bool     `json:"is_sticky"`
}

// DeleteContentCommand represents a command to delete content
type DeleteContentCommand struct {
	ID     int64 `json:"id" binding:"required"`
	UserID int64 `json:"user_id" binding:"required"`
}

// ContentCommandHandler handles content commands
type ContentCommandHandler struct {
	contentRepo content.ContentRepository
	tagRepo     content.TagRepository
	indexRepo   search.SearchRepository
	log         zerolog.Logger
}

// NewContentCommandHandler creates a new content command handler
func NewContentCommandHandler(
	contentRepo content.ContentRepository,
	tagRepo content.TagRepository,
	indexRepo search.SearchRepository,
	log zerolog.Logger,
) *ContentCommandHandler {
	return &ContentCommandHandler{
		contentRepo: contentRepo,
		tagRepo:     tagRepo,
		indexRepo:   indexRepo,
		log:         log.With().Str("handler", "content_command").Logger(),
	}
}

// HandleCreateContent handles the create content command
func (h *ContentCommandHandler) HandleCreateContent(ctx context.Context, cmd *CreateContentCommand) (*content.Content, error) {
	h.log.Info().
		Str("title", cmd.Title).
		Int64("author_id", cmd.AuthorID).
		Msg("Creating content")

	// Set defaults
	if cmd.Status == "" {
		cmd.Status = content.StatusDraft
	}
	if cmd.Visibility == "" {
		cmd.Visibility = content.VisibilityPublic
	}
	if cmd.SourceType == "" {
		cmd.SourceType = content.SourceTypeOriginal
	}

	// Create content entity
	c := &content.Content{
		Title:         cmd.Title,
		Summary:       cmd.Summary,
		Content:       cmd.Content,
		ContentType:   cmd.ContentType,
		Status:        cmd.Status,
		Visibility:    cmd.Visibility,
		AuthorID:      cmd.AuthorID,
		CategoryID:    cmd.CategoryID,
		FeaturedImage: cmd.FeaturedImage,
		SourceURL:     cmd.SourceURL,
		SourceType:    cmd.SourceType,
		IsFeatured:    cmd.IsFeatured,
		IsSticky:      cmd.IsSticky,
	}

	// Auto-generate slug from title
	c.Slug = generateSlug(cmd.Title)

	// Calculate word count and reading time
	c.WordCount = len([]rune(cmd.Content))
	c.ReadingTime = c.WordCount / 200 // ~200 words per minute
	if c.ReadingTime < 1 {
		c.ReadingTime = 1
	}

	// Set published time if status is published
	if c.Status == content.StatusPublished {
		now := time.Now()
		c.PublishedAt = &now
	}

	// Save to database
	if err := h.contentRepo.Create(ctx, c); err != nil {
		h.log.Error().Err(err).Msg("Failed to create content")
		return nil, err
	}

	// Handle tags
	if len(cmd.Tags) > 0 {
		for _, tagName := range cmd.Tags {
			tag, err := h.tagRepo.FindOrCreate(ctx, tagName)
			if err != nil {
				h.log.Warn().Err(err).Str("tag", tagName).Msg("Failed to find or create tag")
				continue
			}
			h.tagRepo.AddContentTag(ctx, c.ID, tag.ID)
		}
	}

	// Index in Elasticsearch for published content
	if c.Status == content.StatusPublished {
		go func() {
			if err := h.indexRepo.Index(ctx, "contents", fmt.Sprintf("%d", c.ID), c); err != nil {
				h.log.Error().Err(err).Int64("content_id", c.ID).Msg("Failed to index content")
			}
		}()
	}

	return c, nil
}

// HandleUpdateContent handles the update content command
func (h *ContentCommandHandler) HandleUpdateContent(ctx context.Context, cmd *UpdateContentCommand) (*content.Content, error) {
	h.log.Info().
		Int64("id", cmd.ID).
		Msg("Updating content")

	// Get existing content
	c, err := h.contentRepo.GetByID(ctx, cmd.ID)
	if err != nil {
		return nil, err
	}

	// Update fields
	if cmd.Title != "" {
		c.Title = cmd.Title
	}
	if cmd.Summary != "" {
		c.Summary = cmd.Summary
	}
	if cmd.Content != "" {
		c.Content = cmd.Content
		c.WordCount = len([]rune(cmd.Content))
		c.ReadingTime = c.WordCount / 200
	}
	if cmd.Status != "" {
		c.Status = cmd.Status
		if cmd.Status == content.StatusPublished && c.PublishedAt == nil {
			now := time.Now()
			c.PublishedAt = &now
		}
	}
	if cmd.Visibility != "" {
		c.Visibility = cmd.Visibility
	}
	if cmd.CategoryID != nil {
		c.CategoryID = cmd.CategoryID
	}
	if cmd.FeaturedImage != "" {
		c.FeaturedImage = cmd.FeaturedImage
	}
	c.IsFeatured = cmd.IsFeatured
	c.IsSticky = cmd.IsSticky

	// Update tags
	if cmd.Tags != nil {
		h.tagRepo.RemoveAllContentTags(ctx, c.ID)
		for _, tagName := range cmd.Tags {
			tag, err := h.tagRepo.FindOrCreate(ctx, tagName)
			if err != nil {
				continue
			}
			h.tagRepo.AddContentTag(ctx, c.ID, tag.ID)
		}
	}

	// Save to database
	if err := h.contentRepo.Update(ctx, c); err != nil {
		return nil, err
	}

	// Update index
	if c.Status == content.StatusPublished {
		go func() {
			if err := h.indexRepo.Update(ctx, "contents", fmt.Sprintf("%d", c.ID), c); err != nil {
				h.log.Error().Err(err).Int64("content_id", c.ID).Msg("Failed to update content index")
			}
		}()
	}

	return c, nil
}

// HandleDeleteContent handles the delete content command
func (h *ContentCommandHandler) HandleDeleteContent(ctx context.Context, cmd *DeleteContentCommand) error {
	h.log.Info().
		Int64("id", cmd.ID).
		Int64("user_id", cmd.UserID).
		Msg("Deleting content")

	// Soft delete
	if err := h.contentRepo.Delete(ctx, cmd.ID); err != nil {
		return err
	}

	// Remove from index
	go func() {
		if err := h.indexRepo.Delete(ctx, "contents", fmt.Sprintf("%d", cmd.ID)); err != nil {
			h.log.Error().Err(err).Int64("content_id", cmd.ID).Msg("Failed to remove content from index")
		}
	}()

	return nil
}

// generateSlug generates a URL-friendly slug from text
func generateSlug(text string) string {
	// Simple slug generation - in production, use a proper slug library
	slug := ""
	for _, r := range text {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '-' {
			slug += string(r)
		} else if r >= 'A' && r <= 'Z' {
			slug += string(r + 32) // Convert to lowercase
		} else if r == ' ' || r == '_' {
			slug += "-"
		}
	}
	return slug
}
