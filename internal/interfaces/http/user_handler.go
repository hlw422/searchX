package http

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/searchx/searchx/internal/domain/user"
	"github.com/searchx/searchx/pkg/utils"
)

type UserHandler struct {
	authService user.AuthService
	rbacService user.RBACService
	userService user.Service
}

func NewUserHandler(authService user.AuthService, rbacService user.RBACService, userService user.Service) *UserHandler {
	return &UserHandler{
		authService: authService,
		rbacService: rbacService,
		userService: userService,
	}
}

// Login handles user login
func (h *UserHandler) Login(c *gin.Context) {
	var req user.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "Invalid request body")
		return
	}

	token, err := h.authService.Authenticate(c.Request.Context(), &req)
	if err != nil {
		utils.Unauthorized(c, "Invalid credentials")
		return
	}

	utils.Success(c, token)
}

// Register handles user registration
func (h *UserHandler) Register(c *gin.Context) {
	var req user.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "Invalid request body")
		return
	}

	newUser, err := h.authService.Register(c.Request.Context(), &req)
	if err != nil {
		utils.InternalError(c, "Registration failed")
		return
	}

	utils.SuccessWithMessage(c, "Registration successful", newUser)
}

// RefreshToken handles token refresh
func (h *UserHandler) RefreshToken(c *gin.Context) {
	var req struct {
		RefreshToken string `json:"refresh_token" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "Invalid request body")
		return
	}

	token, err := h.authService.RefreshToken(c.Request.Context(), req.RefreshToken)
	if err != nil {
		utils.Unauthorized(c, "Invalid refresh token")
		return
	}

	utils.Success(c, token)
}

// GetProfile handles get user profile
func (h *UserHandler) GetProfile(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		utils.Unauthorized(c, "Authentication required")
		return
	}

	profile, err := h.userService.GetUser(c.Request.Context(), userID.(int64))
	if err != nil {
		utils.NotFound(c, "User not found")
		return
	}

	utils.Success(c, profile)
}

// UpdateProfile handles update user profile
func (h *UserHandler) UpdateProfile(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		utils.Unauthorized(c, "Authentication required")
		return
	}

	var req user.UpdateProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "Invalid request body")
		return
	}

	req.ID = userID.(int64)

	profile, err := h.userService.UpdateProfile(c.Request.Context(), &req)
	if err != nil {
		utils.InternalError(c, "Failed to update profile")
		return
	}

	utils.SuccessWithMessage(c, "Profile updated successfully", profile)
}

// ChangePassword handles password change
func (h *UserHandler) ChangePassword(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		utils.Unauthorized(c, "Authentication required")
		return
	}

	var req struct {
		OldPassword string `json:"old_password" binding:"required"`
		NewPassword string `json:"new_password" binding:"required,min=8"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "Invalid request body")
		return
	}

	if err := h.authService.ChangePassword(c.Request.Context(), userID.(int64), req.OldPassword, req.NewPassword); err != nil {
		utils.InternalError(c, "Failed to change password")
		return
	}

	utils.SuccessWithMessage(c, "Password changed successfully", nil)
}

// GetUser handles get user by ID (admin only)
func (h *UserHandler) GetUser(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		utils.BadRequest(c, "Invalid user ID")
		return
	}

	user, err := h.userService.GetUser(c.Request.Context(), id)
	if err != nil {
		utils.NotFound(c, "User not found")
		return
	}

	utils.Success(c, user)
}

// ListUsers handles list users (admin only)
func (h *UserHandler) ListUsers(c *gin.Context) {
	var filter user.UserFilter
	if err := c.ShouldBindQuery(&filter); err != nil {
		utils.BadRequest(c, "Invalid query parameters")
		return
	}

	if filter.Page <= 0 {
		filter.Page = 1
	}
	if filter.Size <= 0 {
		filter.Size = 10
	}

	users, total, err := h.userService.ListUsers(c.Request.Context(), &filter)
	if err != nil {
		utils.InternalError(c, "Failed to list users")
		return
	}

	utils.SuccessPaginated(c, users, total, filter.Page, filter.Size)
}

// UpdateUserStatus handles update user status (admin only)
func (h *UserHandler) UpdateUserStatus(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		utils.BadRequest(c, "Invalid user ID")
		return
	}

	var req struct {
		Status int `json:"status" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "Invalid request body")
		return
	}

	if err := h.userService.UpdateUserStatus(c.Request.Context(), id, req.Status); err != nil {
		utils.InternalError(c, "Failed to update user status")
		return
	}

	utils.SuccessWithMessage(c, "User status updated successfully", nil)
}

// UpdateUserRole handles update user role (admin only)
func (h *UserHandler) UpdateUserRole(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		utils.BadRequest(c, "Invalid user ID")
		return
	}

	var req struct {
		Role string `json:"role" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "Invalid request body")
		return
	}

	if err := h.userService.UpdateUserRole(c.Request.Context(), id, req.Role); err != nil {
		utils.InternalError(c, "Failed to update user role")
		return
	}

	utils.SuccessWithMessage(c, "User role updated successfully", nil)
}

// GetNotifications handles get user notifications
func (h *UserHandler) GetNotifications(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		utils.Unauthorized(c, "Authentication required")
		return
	}

	pageStr := c.DefaultQuery("page", "1")
	page, _ := strconv.Atoi(pageStr)
	if page <= 0 {
		page = 1
	}

	sizeStr := c.DefaultQuery("size", "10")
	size, _ := strconv.Atoi(sizeStr)
	if size <= 0 {
		size = 10
	}

	notifications, total, err := h.userService.GetNotifications(c.Request.Context(), userID.(int64), page, size)
	if err != nil {
		utils.InternalError(c, "Failed to get notifications")
		return
	}

	utils.SuccessPaginated(c, notifications, total, page, size)
}

// MarkNotificationAsRead handles mark notification as read
func (h *UserHandler) MarkNotificationAsRead(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		utils.BadRequest(c, "Invalid notification ID")
		return
	}

	if err := h.userService.MarkNotificationAsRead(c.Request.Context(), id); err != nil {
		utils.InternalError(c, "Failed to mark notification as read")
		return
	}

	utils.SuccessWithMessage(c, "Notification marked as read", nil)
}

// RegisterRoutes registers user routes
func (h *UserHandler) RegisterRoutes(router *gin.RouterGroup) {
	authGroup := router.Group("/auth")
	{
		authGroup.POST("/login", h.Login)
		authGroup.POST("/register", h.Register)
		authGroup.POST("/refresh", h.RefreshToken)
	}

	userGroup := router.Group("/users")
	{
		userGroup.GET("/me", h.GetProfile)
		userGroup.PUT("/me", h.UpdateProfile)
		userGroup.PUT("/me/password", h.ChangePassword)
		userGroup.GET("/me/notifications", h.GetNotifications)
		userGroup.PUT("/me/notifications/:id/read", h.MarkNotificationAsRead)
	}

	adminGroup := router.Group("/admin/users")
	{
		adminGroup.GET("", h.ListUsers)
		adminGroup.GET("/:id", h.GetUser)
		adminGroup.PUT("/:id/status", h.UpdateUserStatus)
		adminGroup.PUT("/:id/role", h.UpdateUserRole)
	}
}