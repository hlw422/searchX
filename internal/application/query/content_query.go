package query

import (
	"context"

	"github.com/searchx/searchx/internal/domain/content"
	"github.com/rs/zerolog"
)

// GetContentQuery represents a query to get content by ID
type GetContentQuery struct {
	ID int64 `json:"id" binding:"required"`
}

// GetContentBySlugQuery represents a query to get content by slug
type GetContentBySlugQuery struct {
	Slug string `json:"slug" binding:"required"`
}

// ListContentsQuery represents a query to list contents
type ListContentsQuery struct {
	Page        int    `json:"page"`
	Size        int    `json:"size"`
	Status      string `json:"status"`
	ContentType string `json:"content_type"`
	CategoryID  *int64 `json:"category_id"`
	AuthorID    *int64 `json:"author_id"`
	Keyword     string `json:"keyword"`
	Sort        string `json:"sort"`
}

// ListCategoriesQuery represents a query to list categories
type ListCategoriesQuery struct {
	Tree       bool `json:"tree"`
	ActiveOnly bool `json:"active_only"`
}

// ListTagsQuery represents a query to list tags
type ListTagsQuery struct {
	Limit   int  `json:"limit"`
	Popular bool `json:"popular"`
}

// ListCommentsQuery represents a query to list comments
type ListCommentsQuery struct {
	ContentID int64 `json:"content_id" binding:"required"`
	Page      int   `json:"page"`
	Size      int   `json:"size"`
}

// ListFavoritesQuery represents a query to list user favorites
type ListFavoritesQuery struct {
	UserID int64 `json:"user_id" binding:"required"`
	Page   int   `json:"page"`
	Size   int   `json:"size"`
}

// ContentQueryHandler handles content queries
type ContentQueryHandler struct {
	contentRepo    content.ContentRepository
	categoryRepo   content.CategoryRepository
	tagRepo        content.TagRepository
	commentRepo    content.CommentRepository
	favoriteRepo   content.UserFavoriteRepository
	log            zerolog.Logger
}

// NewContentQueryHandler creates a new content query handler
func NewContentQueryHandler(
	contentRepo content.ContentRepository,
	categoryRepo content.CategoryRepository,
	tagRepo content.TagRepository,
	commentRepo content.CommentRepository,
	favoriteRepo content.UserFavoriteRepository,
	log zerolog.Logger,
) *ContentQueryHandler {
	return &ContentQueryHandler{
		contentRepo:  contentRepo,
		categoryRepo: categoryRepo,
		tagRepo:      tagRepo,
		commentRepo:  commentRepo,
		favoriteRepo: favoriteRepo,
		log:          log.With().Str("handler", "content_query").Logger(),
	}
}

// HandleGetContent handles get content by ID
func (h *ContentQueryHandler) HandleGetContent(ctx context.Context, q *GetContentQuery) (*content.Content, error) {
	h.log.Debug().Int64("id", q.ID).Msg("Getting content")

	c, err := h.contentRepo.GetByID(ctx, q.ID)
	if err != nil {
		h.log.Error().Err(err).Int64("id", q.ID).Msg("Failed to get content")
		return nil, err
	}

	return c, nil
}

// HandleGetContentBySlug handles get content by slug
func (h *ContentQueryHandler) HandleGetContentBySlug(ctx context.Context, q *GetContentBySlugQuery) (*content.Content, error) {
	h.log.Debug().Str("slug", q.Slug).Msg("Getting content by slug")

	c, err := h.contentRepo.GetBySlug(ctx, q.Slug)
	if err != nil {
		h.log.Error().Err(err).Str("slug", q.Slug).Msg("Failed to get content by slug")
		return nil, err
	}

	return c, nil
}

// HandleListContents handles list contents
func (h *ContentQueryHandler) HandleListContents(ctx context.Context, q *ListContentsQuery) ([]*content.Content, int64, error) {
	h.log.Debug().
		Int("page", q.Page).
		Int("size", q.Size).
		Str("status", q.Status).
		Msg("Listing contents")

	if q.Page <= 0 {
		q.Page = 1
	}
	if q.Size <= 0 {
		q.Size = 20
	}
	if q.Size > 100 {
		q.Size = 100
	}

	filter := &content.ContentFilter{
		CategoryID:  q.CategoryID,
		AuthorID:    q.AuthorID,
		Page:        q.Page,
		Size:        q.Size,
	}
	if q.Status != "" {
		filter.Status = &q.Status
	}
	if q.ContentType != "" {
		filter.ContentType = &q.ContentType
	}
	if q.Keyword != "" {
		filter.Keyword = &q.Keyword
	}

	contents, total, err := h.contentRepo.List(ctx, filter)
	if err != nil {
		h.log.Error().Err(err).Msg("Failed to list contents")
		return nil, 0, err
	}

	return contents, total, nil
}

// HandleListCategories handles list categories
func (h *ContentQueryHandler) HandleListCategories(ctx context.Context, q *ListCategoriesQuery) ([]*content.Category, error) {
	h.log.Debug().
		Bool("tree", q.Tree).
		Bool("active_only", q.ActiveOnly).
		Msg("Listing categories")

	if q.Tree {
		categories, err := h.categoryRepo.GetTree(ctx)
		if err != nil {
			h.log.Error().Err(err).Msg("Failed to get category tree")
			return nil, err
		}
		return categories, nil
	}

	categories, err := h.categoryRepo.List(ctx, q.ActiveOnly)
	if err != nil {
		h.log.Error().Err(err).Msg("Failed to list categories")
		return nil, err
	}

	return categories, nil
}

// HandleListTags handles list tags
func (h *ContentQueryHandler) HandleListTags(ctx context.Context, q *ListTagsQuery) ([]*content.Tag, error) {
	h.log.Debug().
		Int("limit", q.Limit).
		Bool("popular", q.Popular).
		Msg("Listing tags")

	if q.Limit <= 0 {
		q.Limit = 50
	}

	if q.Popular {
		tags, err := h.tagRepo.GetPopular(ctx, q.Limit)
		if err != nil {
			h.log.Error().Err(err).Msg("Failed to get popular tags")
			return nil, err
		}
		return tags, nil
	}

	tags, err := h.tagRepo.List(ctx, false)
	if err != nil {
		h.log.Error().Err(err).Msg("Failed to list tags")
		return nil, err
	}

	if len(tags) > q.Limit {
		tags = tags[:q.Limit]
	}

	return tags, nil
}

// HandleListComments handles list comments
func (h *ContentQueryHandler) HandleListComments(ctx context.Context, q *ListCommentsQuery) ([]*content.Comment, int64, error) {
	h.log.Debug().
		Int64("content_id", q.ContentID).
		Int("page", q.Page).
		Int("size", q.Size).
		Msg("Listing comments")

	if q.Page <= 0 {
		q.Page = 1
	}
	if q.Size <= 0 {
		q.Size = 20
	}

	comments, total, err := h.commentRepo.GetByContentID(ctx, q.ContentID, q.Page, q.Size)
	if err != nil {
		h.log.Error().Err(err).Int64("content_id", q.ContentID).Msg("Failed to list comments")
		return nil, 0, err
	}

	return comments, total, nil
}

// HandleListFavorites handles list user favorites
func (h *ContentQueryHandler) HandleListFavorites(ctx context.Context, q *ListFavoritesQuery) ([]*content.Content, int64, error) {
	h.log.Debug().
		Int64("user_id", q.UserID).
		Int("page", q.Page).
		Int("size", q.Size).
		Msg("Listing favorites")

	if q.Page <= 0 {
		q.Page = 1
	}
	if q.Size <= 0 {
		q.Size = 20
	}

	favorites, total, err := h.favoriteRepo.GetByUserID(ctx, q.UserID, q.Page, q.Size)
	if err != nil {
		h.log.Error().Err(err).Int64("user_id", q.UserID).Msg("Failed to list favorites")
		return nil, 0, err
	}

	// Get content details for each favorite
	contents := make([]*content.Content, 0, len(favorites))
	for _, fav := range favorites {
		c, err := h.contentRepo.GetByID(ctx, fav.ContentID)
		if err != nil {
			h.log.Warn().Err(err).Int64("content_id", fav.ContentID).Msg("Failed to get favorited content")
			continue
		}
		contents = append(contents, c)
	}

	return contents, total, nil
}
