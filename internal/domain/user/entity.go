package user

import (
	"context"
	"time"
)

// Service defines the user domain service
type Service interface {
	// GetUser gets a user by ID
	GetUser(ctx context.Context, id int64) (*User, error)

	// UpdateProfile updates user profile
	UpdateProfile(ctx context.Context, req *UpdateProfileRequest) (*User, error)

	// ListUsers lists users with filter
	ListUsers(ctx context.Context, filter *UserFilter) ([]*User, int64, error)

	// UpdateUserStatus updates user status
	UpdateUserStatus(ctx context.Context, id int64, status int) error

	// UpdateUserRole updates user role
	UpdateUserRole(ctx context.Context, id int64, role string) error

	// GetNotifications gets user notifications
	GetNotifications(ctx context.Context, userID int64, page, size int) ([]*Notification, int64, error)

	// MarkNotificationAsRead marks a notification as read
	MarkNotificationAsRead(ctx context.Context, id int64) error
}

// UpdateProfileRequest represents a profile update request
type UpdateProfileRequest struct {
	ID       int64  `json:"id"`
	Nickname string `json:"nickname,omitempty"`
	Avatar   string `json:"avatar,omitempty"`
	Bio      string `json:"bio,omitempty"`
	Phone    string `json:"phone,omitempty"`
}

// User represents a user entity
type User struct {
	ID              int64      `json:"id"`
	UUID            string     `json:"uuid"`
	Username        string     `json:"username"`
	Email           string     `json:"email"`
	Phone           string     `json:"phone,omitempty"`
	PasswordHash    string     `json:"-"`
	Nickname        string     `json:"nickname"`
	Avatar          string     `json:"avatar,omitempty"`
	Bio             string     `json:"bio,omitempty"`
	Status          int        `json:"status"`
	Role            string     `json:"role"`
	LastLoginAt     *time.Time `json:"last_login_at,omitempty"`
	LastLoginIP     string     `json:"last_login_ip,omitempty"`
	LoginCount      int        `json:"login_count"`
	EmailVerifiedAt *time.Time `json:"email_verified_at,omitempty"`
	PhoneVerifiedAt *time.Time `json:"phone_verified_at,omitempty"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
	DeletedAt       *time.Time `json:"deleted_at,omitempty"`

	// Relations
	Roles       []Role       `json:"roles,omitempty"`
	Permissions []Permission `json:"permissions,omitempty"`
}

// Role represents a role entity
type Role struct {
	ID          int64     `json:"id"`
	Name        string    `json:"name"`
	DisplayName string    `json:"display_name"`
	Description string    `json:"description"`
	IsSystem    bool      `json:"is_system"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`

	// Relations
	Permissions []Permission `json:"permissions,omitempty"`
}

// Permission represents a permission entity
type Permission struct {
	ID           int64     `json:"id"`
	RoleID       int64     `json:"role_id"`
	Permission   string    `json:"permission"`
	ResourceType string    `json:"resource_type,omitempty"`
	CreatedAt    time.Time `json:"created_at"`
}

// UserRole represents a user-role association
type UserRole struct {
	ID        int64     `json:"id"`
	UserID    int64     `json:"user_id"`
	RoleID    int64     `json:"role_id"`
	CreatedAt time.Time `json:"created_at"`
}

// User status constants
const (
	StatusDisabled = 0
	StatusEnabled  = 1
)

// Role constants
const (
	RoleSuperAdmin = "super_admin"
	RoleAdmin      = "admin"
	RoleEditor     = "editor"
	RoleUser       = "user"
	RoleGuest      = "guest"
)

// JWT claims
type Claims struct {
	UserID   int64  `json:"user_id"`
	Username string `json:"username"`
	Role     string `json:"role"`
}

// LoginRequest represents a login request
type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// RegisterRequest represents a registration request
type RegisterRequest struct {
	Username string `json:"username" binding:"required,min=3,max=50"`
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=8"`
	Nickname string `json:"nickname"`
}

// TokenResponse represents a token response
type TokenResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	TokenType    string `json:"token_type"`
	ExpiresIn    int    `json:"expires_in"`
}

// Notification represents a notification entity
type Notification struct {
	ID        int64      `json:"id"`
	UserID    int64      `json:"user_id"`
	Type      string     `json:"type"`
	Title     string     `json:"title"`
	Content   string     `json:"content"`
	Data      string     `json:"data,omitempty"`
	IsRead    bool       `json:"is_read"`
	ReadAt    *time.Time `json:"read_at,omitempty"`
	CreatedAt time.Time  `json:"created_at"`
}