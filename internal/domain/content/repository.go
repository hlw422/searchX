package content

import (
	"context"
)

// Service defines the content domain service
type Service interface {
	// CreateContent creates new content
	CreateContent(ctx context.Context, req *CreateContentRequest) (*Content, error)

	// GetContent gets content by ID
	GetContent(ctx context.Context, id int64) (*Content, error)

	// GetContentBySlug gets content by slug
	GetContentBySlug(ctx context.Context, slug string) (*Content, error)

	// UpdateContent updates content
	UpdateContent(ctx context.Context, req *UpdateContentRequest) (*Content, error)

	// DeleteContent deletes content
	DeleteContent(ctx context.Context, id int64) error

	// ListContents lists contents with filter
	ListContents(ctx context.Context, filter *ContentFilter) ([]*Content, int64, error)

	// LikeContent likes content
	LikeContent(ctx context.Context, userID, contentID int64) error

	// UnlikeContent unlikes content
	UnlikeContent(ctx context.Context, userID, contentID int64) error

	// FavoriteContent favorites content
	FavoriteContent(ctx context.Context, userID, contentID int64) error

	// UnfavoriteContent unfavorites content
	UnfavoriteContent(ctx context.Context, userID, contentID int64) error
}

// CreateContentRequest represents a content creation request
type CreateContentRequest struct {
	Title       string `json:"title" binding:"required"`
	Slug        string `json:"slug"`
	Summary     string `json:"summary"`
	Content     string `json:"content" binding:"required"`
	ContentType string `json:"content_type"`
	Status      string `json:"status"`
	Visibility  string `json:"visibility"`
	AuthorID    int64  `json:"author_id"`
	CategoryID  *int64 `json:"category_id,omitempty"`
	SourceURL   string `json:"source_url,omitempty"`
	SourceType  string `json:"source_type,omitempty"`
	IsFeatured  bool   `json:"is_featured"`
	IsSticky    bool   `json:"is_sticky"`
}

// UpdateContentRequest represents a content update request
type UpdateContentRequest struct {
	ID          int64  `json:"id"`
	Title       string `json:"title"`
	Slug        string `json:"slug"`
	Summary     string `json:"summary"`
	Content     string `json:"content"`
	ContentType string `json:"content_type"`
	Status      string `json:"status"`
	Visibility  string `json:"visibility"`
	CategoryID  *int64 `json:"category_id,omitempty"`
	SourceURL   string `json:"source_url,omitempty"`
	IsFeatured  *bool  `json:"is_featured,omitempty"`
	IsSticky    *bool  `json:"is_sticky,omitempty"`
}

// ContentRepository defines the interface for content operations
type ContentRepository interface {
	Create(ctx context.Context, content *Content) error
	GetByID(ctx context.Context, id int64) (*Content, error)
	GetByUUID(ctx context.Context, uuid string) (*Content, error)
	GetBySlug(ctx context.Context, slug string) (*Content, error)
	Update(ctx context.Context, content *Content) error
	Delete(ctx context.Context, id int64) error
	List(ctx context.Context, filter *ContentFilter) ([]*Content, int64, error)
	GetByAuthorID(ctx context.Context, authorID int64, page, size int) ([]*Content, int64, error)
	GetByCategoryID(ctx context.Context, categoryID int64, page, size int) ([]*Content, int64, error)
	GetByTagID(ctx context.Context, tagID int64, page, size int) ([]*Content, int64, error)
	GetPublished(ctx context.Context, page, size int) ([]*Content, int64, error)
	GetFeatured(ctx context.Context, limit int) ([]*Content, error)
	GetRecent(ctx context.Context, limit int) ([]*Content, error)
	IncrementViewCount(ctx context.Context, id int64) error
	IncrementLikeCount(ctx context.Context, id int64) error
	DecrementLikeCount(ctx context.Context, id int64) error
	IncrementCommentCount(ctx context.Context, id int64) error
	DecrementCommentCount(ctx context.Context, id int64) error
	IncrementShareCount(ctx context.Context, id int64) error
	IncrementFavoriteCount(ctx context.Context, id int64) error
	DecrementFavoriteCount(ctx context.Context, id int64) error
}

type ContentFilter struct {
	AuthorID    *int64  `json:"author_id,omitempty"`
	CategoryID  *int64  `json:"category_id,omitempty"`
	TagID       *int64  `json:"tag_id,omitempty"`
	ContentType *string `json:"content_type,omitempty"`
	Status      *string `json:"status,omitempty"`
	Visibility  *string `json:"visibility,omitempty"`
	IsFeatured  *bool   `json:"is_featured,omitempty"`
	Keyword     *string `json:"keyword,omitempty"`
	StartDate   *string `json:"start_date,omitempty"`
	EndDate     *string `json:"end_date,omitempty"`
	Page        int     `json:"page"`
	Size        int     `json:"size"`
	SortBy      string  `json:"sort_by"`
	SortOrder   string  `json:"sort_order"`
}

// CategoryRepository defines the interface for category operations
type CategoryRepository interface {
	Create(ctx context.Context, category *Category) error
	GetByID(ctx context.Context, id int64) (*Category, error)
	GetBySlug(ctx context.Context, slug string) (*Category, error)
	Update(ctx context.Context, category *Category) error
	Delete(ctx context.Context, id int64) error
	List(ctx context.Context, activeOnly bool) ([]*Category, error)
	GetTree(ctx context.Context) ([]*Category, error)
	GetByParentID(ctx context.Context, parentID int64) ([]*Category, error)
	UpdateContentCount(ctx context.Context, id int64, delta int) error
}

// TagRepository defines the interface for tag operations
type TagRepository interface {
	Create(ctx context.Context, tag *Tag) error
	GetByID(ctx context.Context, id int64) (*Tag, error)
	GetBySlug(ctx context.Context, slug string) (*Tag, error)
	GetByName(ctx context.Context, name string) (*Tag, error)
	FindOrCreate(ctx context.Context, name string) (*Tag, error)
	Update(ctx context.Context, tag *Tag) error
	Delete(ctx context.Context, id int64) error
	List(ctx context.Context, activeOnly bool) ([]*Tag, error)
	GetPopular(ctx context.Context, limit int) ([]*Tag, error)
	UpdateContentCount(ctx context.Context, id int64, delta int) error
	GetByContentID(ctx context.Context, contentID int64) ([]*Tag, error)
	AddContentTag(ctx context.Context, contentID, tagID int64) error
	RemoveContentTag(ctx context.Context, contentID, tagID int64) error
	RemoveAllContentTags(ctx context.Context, contentID int64) error
}

// CommentRepository defines the interface for comment operations
type CommentRepository interface {
	Create(ctx context.Context, comment *Comment) error
	GetByID(ctx context.Context, id int64) (*Comment, error)
	GetByContentID(ctx context.Context, contentID int64, page, size int) ([]*Comment, int64, error)
	GetByUserID(ctx context.Context, userID int64, page, size int) ([]*Comment, int64, error)
	Update(ctx context.Context, comment *Comment) error
	Delete(ctx context.Context, id int64) error
	GetReplies(ctx context.Context, parentID int64) ([]*Comment, error)
}

// DocumentRepository defines the interface for document operations
type DocumentRepository interface {
	Create(ctx context.Context, doc *Document) error
	GetByID(ctx context.Context, id int64) (*Document, error)
	GetByUUID(ctx context.Context, uuid string) (*Document, error)
	Update(ctx context.Context, doc *Document) error
	Delete(ctx context.Context, id int64) error
	List(ctx context.Context, filter *DocumentFilter) ([]*Document, int64, error)
	GetByUploadedBy(ctx context.Context, userID int64, page, size int) ([]*Document, int64, error)
	UpdateStatus(ctx context.Context, id int64, status string) error
}

type DocumentFilter struct {
	FileType *string `json:"file_type,omitempty"`
	Status   *string `json:"status,omitempty"`
	Keyword  *string `json:"keyword,omitempty"`
	Page     int     `json:"page"`
	Size     int     `json:"size"`
}

// ContentViewRepository defines the interface for content view operations
type ContentViewRepository interface {
	Create(ctx context.Context, view *ContentView) error
	GetViewCount(ctx context.Context, contentID int64) (int64, error)
	GetViewsByContentID(ctx context.Context, contentID int64, page, size int) ([]*ContentView, int64, error)
}

// UserFavoriteRepository defines the interface for user favorite operations
type UserFavoriteRepository interface {
	Create(ctx context.Context, favorite *UserFavorite) error
	Delete(ctx context.Context, userID, contentID int64) error
	Exists(ctx context.Context, userID, contentID int64) (bool, error)
	GetByUserID(ctx context.Context, userID int64, page, size int) ([]*UserFavorite, int64, error)
}

// UserLikeRepository defines the interface for user like operations
type UserLikeRepository interface {
	Create(ctx context.Context, like *UserLike) error
	Delete(ctx context.Context, userID, contentID int64) error
	Exists(ctx context.Context, userID, contentID int64) (bool, error)
	GetByUserID(ctx context.Context, userID int64, page, size int) ([]*UserLike, int64, error)
}