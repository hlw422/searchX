package command

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"time"

	"github.com/searchx/searchx/internal/domain/user"
	"github.com/searchx/searchx/pkg/errors"
	"github.com/rs/zerolog"
	"golang.org/x/crypto/bcrypt"
)

// RegisterCommand represents a user registration command
type RegisterCommand struct {
	Username string `json:"username" binding:"required,min=3,max=50"`
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=8"`
	Nickname string `json:"nickname"`
}

// LoginCommand represents a user login command
type LoginCommand struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// UpdateProfileCommand represents a profile update command
type UpdateProfileCommand struct {
	UserID   int64  `json:"user_id" binding:"required"`
	Nickname string `json:"nickname"`
	Avatar   string `json:"avatar"`
	Bio      string `json:"bio"`
}

// ChangePasswordCommand represents a password change command
type ChangePasswordCommand struct {
	UserID      int64  `json:"user_id" binding:"required"`
	OldPassword string `json:"old_password" binding:"required"`
	NewPassword string `json:"new_password" binding:"required,min=8"`
}

// UpdateUserRoleCommand represents a role update command
type UpdateUserRoleCommand struct {
	UserID int64  `json:"user_id" binding:"required"`
	Role   string `json:"role" binding:"required"`
}

// UpdateUserStatusCommand represents a status update command
type UpdateUserStatusCommand struct {
	UserID int64 `json:"user_id" binding:"required"`
	Status int   `json:"status" binding:"required"`
}

// UserCommandHandler handles user commands
type UserCommandHandler struct {
	userRepo user.UserRepository
	roleRepo user.RoleRepository
	log      zerolog.Logger
}

// NewUserCommandHandler creates a new user command handler
func NewUserCommandHandler(
	userRepo user.UserRepository,
	roleRepo user.RoleRepository,
	log zerolog.Logger,
) *UserCommandHandler {
	return &UserCommandHandler{
		userRepo: userRepo,
		roleRepo: roleRepo,
		log:      log.With().Str("handler", "user_command").Logger(),
	}
}

// HandleRegister handles user registration
func (h *UserCommandHandler) HandleRegister(ctx context.Context, cmd *RegisterCommand) (*user.User, *user.TokenResponse, error) {
	h.log.Info().Str("username", cmd.Username).Msg("Registering user")

	// Check if username exists
	existingUser, _ := h.userRepo.GetByUsername(ctx, cmd.Username)
	if existingUser != nil {
		return nil, nil, errors.NewConflictError("Username already exists")
	}

	// Check if email exists
	existingUser, _ = h.userRepo.GetByEmail(ctx, cmd.Email)
	if existingUser != nil {
		return nil, nil, errors.NewConflictError("Email already exists")
	}

	// Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(cmd.Password), bcrypt.DefaultCost)
	if err != nil {
		h.log.Error().Err(err).Msg("Failed to hash password")
		return nil, nil, errors.NewInternalServerError("Failed to process password")
	}

	// Generate UUID
	uuid := generateUUID()

	// Create user
	u := &user.User{
		UUID:         uuid,
		Username:     cmd.Username,
		Email:        cmd.Email,
		PasswordHash: string(hashedPassword),
		Nickname:     cmd.Nickname,
		Status:       user.StatusEnabled,
		Role:         user.RoleUser,
		LoginCount:   0,
	}

	if u.Nickname == "" {
		u.Nickname = cmd.Username
	}

	if err := h.userRepo.Create(ctx, u); err != nil {
		h.log.Error().Err(err).Msg("Failed to create user")
		return nil, nil, err
	}

	// Generate tokens
	tokens, err := h.generateTokens(u)
	if err != nil {
		h.log.Error().Err(err).Msg("Failed to generate tokens")
		return nil, nil, err
	}

	// Clear password hash
	u.PasswordHash = ""

	return u, tokens, nil
}

// HandleLogin handles user login
func (h *UserCommandHandler) HandleLogin(ctx context.Context, cmd *LoginCommand) (*user.User, *user.TokenResponse, error) {
	h.log.Info().Str("username", cmd.Username).Msg("User login")

	// Get user by username
	u, err := h.userRepo.GetByUsername(ctx, cmd.Username)
	if err != nil {
		return nil, nil, errors.NewUnauthorizedError("Invalid username or password")
	}

	// Check if user is enabled
	if u.Status != user.StatusEnabled {
		return nil, nil, errors.NewUnauthorizedError("Account is disabled")
	}

	// Verify password
	if err := bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(cmd.Password)); err != nil {
		return nil, nil, errors.NewUnauthorizedError("Invalid username or password")
	}

	// Update login info
	now := time.Now()
	u.LastLoginAt = &now
	u.LoginCount++
	h.userRepo.Update(ctx, u)

	// Generate tokens
	tokens, err := h.generateTokens(u)
	if err != nil {
		return nil, nil, err
	}

	// Clear password hash
	u.PasswordHash = ""

	return u, tokens, nil
}

// HandleUpdateProfile handles profile update
func (h *UserCommandHandler) HandleUpdateProfile(ctx context.Context, cmd *UpdateProfileCommand) (*user.User, error) {
	h.log.Info().Int64("user_id", cmd.UserID).Msg("Updating profile")

	u, err := h.userRepo.GetByID(ctx, cmd.UserID)
	if err != nil {
		return nil, err
	}

	if cmd.Nickname != "" {
		u.Nickname = cmd.Nickname
	}
	if cmd.Avatar != "" {
		u.Avatar = cmd.Avatar
	}
	if cmd.Bio != "" {
		u.Bio = cmd.Bio
	}

	if err := h.userRepo.Update(ctx, u); err != nil {
		return nil, err
	}

	u.PasswordHash = ""
	return u, nil
}

// HandleChangePassword handles password change
func (h *UserCommandHandler) HandleChangePassword(ctx context.Context, cmd *ChangePasswordCommand) error {
	h.log.Info().Int64("user_id", cmd.UserID).Msg("Changing password")

	u, err := h.userRepo.GetByID(ctx, cmd.UserID)
	if err != nil {
		return err
	}

	// Verify old password
	if err := bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(cmd.OldPassword)); err != nil {
		return errors.NewBadRequestError("Invalid old password")
	}

	// Hash new password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(cmd.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		return errors.NewInternalServerError("Failed to process password")
	}

	u.PasswordHash = string(hashedPassword)
	return h.userRepo.Update(ctx, u)
}

// HandleUpdateUserRole handles role update
func (h *UserCommandHandler) HandleUpdateUserRole(ctx context.Context, cmd *UpdateUserRoleCommand) error {
	h.log.Info().
		Int64("user_id", cmd.UserID).
		Str("role", cmd.Role).
		Msg("Updating user role")

	u, err := h.userRepo.GetByID(ctx, cmd.UserID)
	if err != nil {
		return err
	}

	u.Role = cmd.Role
	return h.userRepo.Update(ctx, u)
}

// HandleUpdateUserStatus handles status update
func (h *UserCommandHandler) HandleUpdateUserStatus(ctx context.Context, cmd *UpdateUserStatusCommand) error {
	h.log.Info().
		Int64("user_id", cmd.UserID).
		Int("status", cmd.Status).
		Msg("Updating user status")

	u, err := h.userRepo.GetByID(ctx, cmd.UserID)
	if err != nil {
		return err
	}

	u.Status = cmd.Status
	return h.userRepo.Update(ctx, u)
}

// generateTokens generates access and refresh tokens
func (h *UserCommandHandler) generateTokens(u *user.User) (*user.TokenResponse, error) {
	// In production, use JWT with proper signing
	accessToken := generateUUID()
	refreshToken := generateUUID()

	return &user.TokenResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		TokenType:    "Bearer",
		ExpiresIn:    3600, // 1 hour
	}, nil
}

// generateUUID generates a random UUID
func generateUUID() string {
	b := make([]byte, 16)
	rand.Read(b)
	return hex.EncodeToString(b)
}