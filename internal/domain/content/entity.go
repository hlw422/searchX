package content

import (
	"time"
)

// Content represents a content entity
type Content struct {
	ID            int64      `json:"id"`
	UUID          string     `json:"uuid"`
	Title         string     `json:"title"`
	Slug          string     `json:"slug"`
	Summary       string     `json:"summary"`
	Content       string     `json:"content"`
	ContentType   string     `json:"content_type"`
	Status        string     `json:"status"`
	Visibility    string     `json:"visibility"`
	AuthorID      int64      `json:"author_id"`
	CategoryID    *int64     `json:"category_id,omitempty"`
	FeaturedImage string     `json:"featured_image,omitempty"`
	SourceURL     string     `json:"source_url,omitempty"`
	SourceType    string     `json:"source_type,omitempty"`
	WordCount     int        `json:"word_count"`
	ReadingTime   int        `json:"reading_time"`
	ViewCount     int64      `json:"view_count"`
	LikeCount     int64      `json:"like_count"`
	CommentCount  int64      `json:"comment_count"`
	ShareCount    int64      `json:"share_count"`
	FavoriteCount int64      `json:"favorite_count"`
	IsFeatured    bool       `json:"is_featured"`
	IsSticky      bool       `json:"is_sticky"`
	PublishedAt   *time.Time `json:"published_at,omitempty"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
	DeletedAt     *time.Time `json:"deleted_at,omitempty"`

	// Relations
	Author   *User      `json:"author,omitempty"`
	Category *Category  `json:"category,omitempty"`
	Tags     []Tag      `json:"tags,omitempty"`
}

// User represents a user (minimal info for content)
type User struct {
	ID       int64  `json:"id"`
	Username string `json:"username"`
	Nickname string `json:"nickname"`
	Avatar   string `json:"avatar"`
}

// Category represents a content category
type Category struct {
	ID          int64      `json:"id"`
	UUID        string     `json:"uuid"`
	Name        string     `json:"name"`
	Slug        string     `json:"slug"`
	Description string     `json:"description"`
	ParentID    *int64     `json:"parent_id,omitempty"`
	Level       int        `json:"level"`
	Path        string     `json:"path"`
	Icon        string     `json:"icon,omitempty"`
	Color       string     `json:"color,omitempty"`
	SortOrder   int        `json:"sort_order"`
	ContentCount int64     `json:"content_count"`
	IsActive    bool       `json:"is_active"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`

	// Relations
	Children []Category `json:"children,omitempty"`
}

// Tag represents a content tag
type Tag struct {
	ID           int64     `json:"id"`
	UUID         string    `json:"uuid"`
	Name         string    `json:"name"`
	Slug         string    `json:"slug"`
	Description  string    `json:"description"`
	Color        string    `json:"color,omitempty"`
	ContentCount int64     `json:"content_count"`
	IsActive     bool      `json:"is_active"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// Comment represents a content comment
type Comment struct {
	ID         int64      `json:"id"`
	UUID       string     `json:"uuid"`
	ContentID  int64      `json:"content_id"`
	UserID     int64      `json:"user_id"`
	ParentID   *int64     `json:"parent_id,omitempty"`
	Content    string     `json:"content"`
	Status     string     `json:"status"`
	LikeCount  int64      `json:"like_count"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`
	DeletedAt  *time.Time `json:"deleted_at,omitempty"`

	// Relations
	User     *User     `json:"user,omitempty"`
	Children []Comment `json:"children,omitempty"`
}

// Document represents an uploaded document
type Document struct {
	ID         int64      `json:"id"`
	UUID       string     `json:"uuid"`
	Title      string     `json:"title"`
	FileName   string     `json:"file_name"`
	FilePath   string     `json:"file_path"`
	FileSize   int64      `json:"file_size"`
	FileType   string     `json:"file_type"`
	MimeType   string     `json:"mime_type"`
	Content    string     `json:"content"`
	PageCount  int        `json:"page_count"`
	Language   string     `json:"language"`
	Author     string     `json:"author"`
	UploadedBy int64      `json:"uploaded_by"`
	Status     string     `json:"status"`
	IndexedAt  *time.Time `json:"indexed_at,omitempty"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`
	DeletedAt  *time.Time `json:"deleted_at,omitempty"`
}

// ContentView represents a content view record
type ContentView struct {
	ID        int64     `json:"id"`
	ContentID int64     `json:"content_id"`
	UserID    *int64    `json:"user_id,omitempty"`
	SessionID string    `json:"session_id"`
	IPAddress string    `json:"ip_address"`
	UserAgent string    `json:"user_agent"`
	Referer   string    `json:"referer"`
	Duration  int       `json:"duration"`
	CreatedAt time.Time `json:"created_at"`
}

// UserFavorite represents a user favorite
type UserFavorite struct {
	ID        int64     `json:"id"`
	UserID    int64     `json:"user_id"`
	ContentID int64     `json:"content_id"`
	CreatedAt time.Time `json:"created_at"`
}

// UserLike represents a user like
type UserLike struct {
	ID        int64     `json:"id"`
	UserID    int64     `json:"user_id"`
	ContentID int64     `json:"content_id"`
	CreatedAt time.Time `json:"created_at"`
}

// Content status constants
const (
	StatusDraft     = "draft"
	StatusPending   = "pending"
	StatusPublished = "published"
	StatusArchived  = "archived"
	StatusDeleted   = "deleted"
)

// Content type constants
const (
	TypeArticle  = "article"
	TypeDocument = "document"
	TypeWiki     = "wiki"
	TypeCode     = "code"
)

// Visibility constants
const (
	VisibilityPublic   = "public"
	VisibilityPrivate  = "private"
	VisibilityInternal = "internal"
)

// Source type constants
const (
	SourceTypeOriginal = "original"
	SourceTypeCrawled  = "crawled"
	SourceTypeImported = "imported"
)