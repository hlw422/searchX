package user

import (
	"context"
)

// UserRepository defines the interface for user operations
type UserRepository interface {
	Create(ctx context.Context, user *User) error
	GetByID(ctx context.Context, id int64) (*User, error)
	GetByUUID(ctx context.Context, uuid string) (*User, error)
	GetByUsername(ctx context.Context, username string) (*User, error)
	GetByEmail(ctx context.Context, email string) (*User, error)
	GetByPhone(ctx context.Context, phone string) (*User, error)
	Update(ctx context.Context, user *User) error
	Delete(ctx context.Context, id int64) error
	List(ctx context.Context, filter *UserFilter) ([]*User, int64, error)
	UpdateLastLogin(ctx context.Context, id int64, ip string) error
	IncrementLoginCount(ctx context.Context, id int64) error
	UpdatePassword(ctx context.Context, id int64, passwordHash string) error
	UpdateStatus(ctx context.Context, id int64, status int) error
	UpdateRole(ctx context.Context, id int64, role string) error
}

type UserFilter struct {
	Keyword  *string `json:"keyword,omitempty"`
	Status   *int    `json:"status,omitempty"`
	Role     *string `json:"role,omitempty"`
	Page     int     `json:"page"`
	Size     int     `json:"size"`
	SortBy   string  `json:"sort_by"`
	SortOrder string `json:"sort_order"`
}

// RoleRepository defines the interface for role operations
type RoleRepository interface {
	Create(ctx context.Context, role *Role) error
	GetByID(ctx context.Context, id int64) (*Role, error)
	GetByName(ctx context.Context, name string) (*Role, error)
	Update(ctx context.Context, role *Role) error
	Delete(ctx context.Context, id int64) error
	List(ctx context.Context) ([]*Role, error)
}

// PermissionRepository defines the interface for permission operations
type PermissionRepository interface {
	Create(ctx context.Context, perm *Permission) error
	GetByRoleID(ctx context.Context, roleID int64) ([]*Permission, error)
	Delete(ctx context.Context, id int64) error
	DeleteByRoleID(ctx context.Context, roleID int64) error
}

// UserRoleRepository defines the interface for user-role operations
type UserRoleRepository interface {
	Create(ctx context.Context, ur *UserRole) error
	Delete(ctx context.Context, userID, roleID int64) error
	GetByUserID(ctx context.Context, userID int64) ([]*UserRole, error)
	DeleteByUserID(ctx context.Context, userID int64) error
}

// NotificationRepository defines the interface for notification operations
type NotificationRepository interface {
	Create(ctx context.Context, notification *Notification) error
	GetByID(ctx context.Context, id int64) (*Notification, error)
	GetByUserID(ctx context.Context, userID int64, page, size int) ([]*Notification, int64, error)
	GetUnreadCount(ctx context.Context, userID int64) (int64, error)
	MarkAsRead(ctx context.Context, id int64) error
	MarkAllAsRead(ctx context.Context, userID int64) error
	Delete(ctx context.Context, id int64) error
	DeleteByUserID(ctx context.Context, userID int64) error
}

// AuthService defines the interface for authentication operations
type AuthService interface {
	// Authenticate validates credentials and returns tokens
	Authenticate(ctx context.Context, req *LoginRequest) (*TokenResponse, error)

	// Register creates a new user account
	Register(ctx context.Context, req *RegisterRequest) (*User, error)

	// RefreshToken refreshes an access token
	RefreshToken(ctx context.Context, refreshToken string) (*TokenResponse, error)

	// ValidateToken validates an access token
	ValidateToken(ctx context.Context, accessToken string) (*Claims, error)

	// RevokeToken revokes a token
	RevokeToken(ctx context.Context, token string) error

	// ChangePassword changes a user's password
	ChangePassword(ctx context.Context, userID int64, oldPassword, newPassword string) error

	// ResetPassword initiates a password reset
	ResetPassword(ctx context.Context, email string) error

	// ConfirmResetPassword confirms a password reset
	ConfirmResetPassword(ctx context.Context, token, newPassword string) error
}

// RBACService defines the interface for RBAC operations
type RBACService interface {
	// HasPermission checks if a user has a specific permission
	HasPermission(ctx context.Context, userID int64, permission string) (bool, error)

	// HasRole checks if a user has a specific role
	HasRole(ctx context.Context, userID int64, role string) (bool, error)

	// GetUserPermissions returns all permissions for a user
	GetUserPermissions(ctx context.Context, userID int64) ([]string, error)

	// AssignRole assigns a role to a user
	AssignRole(ctx context.Context, userID int64, roleName string) error

	// RevokeRole revokes a role from a user
	RevokeRole(ctx context.Context, userID int64, roleName string) error

	// GrantPermission grants a permission to a user
	GrantPermission(ctx context.Context, userID int64, permission string, resourceType string, resourceID string) error

	// RevokePermission revokes a permission from a user
	RevokePermission(ctx context.Context, userID int64, permission string, resourceType string, resourceID string) error
}