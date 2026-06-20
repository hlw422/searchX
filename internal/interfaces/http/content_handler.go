package http

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/searchx/searchx/internal/domain/content"
	"github.com/searchx/searchx/pkg/utils"
)

type ContentHandler struct {
	contentService content.Service
}

func NewContentHandler(contentService content.Service) *ContentHandler {
	return &ContentHandler{
		contentService: contentService,
	}
}

// CreateContent handles content creation
func (h *ContentHandler) CreateContent(c *gin.Context) {
	var req content.CreateContentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "Invalid request body")
		return
	}

	userID, exists := c.Get("user_id")
	if !exists {
		utils.Unauthorized(c, "Authentication required")
		return
	}

	req.AuthorID = userID.(int64)

	result, err := h.contentService.CreateContent(c.Request.Context(), &req)
	if err != nil {
		utils.InternalError(c, "Failed to create content")
		return
	}

	utils.SuccessWithMessage(c, "Content created successfully", result)
}

// GetContent handles get content by ID
func (h *ContentHandler) GetContent(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		utils.BadRequest(c, "Invalid content ID")
		return
	}

	result, err := h.contentService.GetContent(c.Request.Context(), id)
	if err != nil {
		utils.NotFound(c, "Content not found")
		return
	}

	utils.Success(c, result)
}

// GetContentBySlug handles get content by slug
func (h *ContentHandler) GetContentBySlug(c *gin.Context) {
	slug := c.Param("slug")
	if slug == "" {
		utils.BadRequest(c, "Slug is required")
		return
	}

	result, err := h.contentService.GetContentBySlug(c.Request.Context(), slug)
	if err != nil {
		utils.NotFound(c, "Content not found")
		return
	}

	utils.Success(c, result)
}

// UpdateContent handles content update
func (h *ContentHandler) UpdateContent(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		utils.BadRequest(c, "Invalid content ID")
		return
	}

	var req content.UpdateContentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "Invalid request body")
		return
	}

	req.ID = id

	result, err := h.contentService.UpdateContent(c.Request.Context(), &req)
	if err != nil {
		utils.InternalError(c, "Failed to update content")
		return
	}

	utils.SuccessWithMessage(c, "Content updated successfully", result)
}

// DeleteContent handles content deletion
func (h *ContentHandler) DeleteContent(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		utils.BadRequest(c, "Invalid content ID")
		return
	}

	if err := h.contentService.DeleteContent(c.Request.Context(), id); err != nil {
		utils.InternalError(c, "Failed to delete content")
		return
	}

	utils.SuccessWithMessage(c, "Content deleted successfully", nil)
}

// ListContents handles list contents
func (h *ContentHandler) ListContents(c *gin.Context) {
	var filter content.ContentFilter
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

	contents, total, err := h.contentService.ListContents(c.Request.Context(), &filter)
	if err != nil {
		utils.InternalError(c, "Failed to list contents")
		return
	}

	utils.SuccessPaginated(c, contents, total, filter.Page, filter.Size)
}

// LikeContent handles content like
func (h *ContentHandler) LikeContent(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		utils.BadRequest(c, "Invalid content ID")
		return
	}

	userID, exists := c.Get("user_id")
	if !exists {
		utils.Unauthorized(c, "Authentication required")
		return
	}

	if err := h.contentService.LikeContent(c.Request.Context(), userID.(int64), id); err != nil {
		utils.InternalError(c, "Failed to like content")
		return
	}

	utils.SuccessWithMessage(c, "Content liked successfully", nil)
}

// UnlikeContent handles content unlike
func (h *ContentHandler) UnlikeContent(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		utils.BadRequest(c, "Invalid content ID")
		return
	}

	userID, exists := c.Get("user_id")
	if !exists {
		utils.Unauthorized(c, "Authentication required")
		return
	}

	if err := h.contentService.UnlikeContent(c.Request.Context(), userID.(int64), id); err != nil {
		utils.InternalError(c, "Failed to unlike content")
		return
	}

	utils.SuccessWithMessage(c, "Content unliked successfully", nil)
}

// FavoriteContent handles content favorite
func (h *ContentHandler) FavoriteContent(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		utils.BadRequest(c, "Invalid content ID")
		return
	}

	userID, exists := c.Get("user_id")
	if !exists {
		utils.Unauthorized(c, "Authentication required")
		return
	}

	if err := h.contentService.FavoriteContent(c.Request.Context(), userID.(int64), id); err != nil {
		utils.InternalError(c, "Failed to favorite content")
		return
	}

	utils.SuccessWithMessage(c, "Content favorited successfully", nil)
}

// UnfavoriteContent handles content unfavorite
func (h *ContentHandler) UnfavoriteContent(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		utils.BadRequest(c, "Invalid content ID")
		return
	}

	userID, exists := c.Get("user_id")
	if !exists {
		utils.Unauthorized(c, "Authentication required")
		return
	}

	if err := h.contentService.UnfavoriteContent(c.Request.Context(), userID.(int64), id); err != nil {
		utils.InternalError(c, "Failed to unfavorite content")
		return
	}

	utils.SuccessWithMessage(c, "Content unfavorited successfully", nil)
}

// RegisterRoutes registers content routes
func (h *ContentHandler) RegisterRoutes(router *gin.RouterGroup) {
	contentGroup := router.Group("/contents")
	{
		contentGroup.POST("", h.CreateContent)
		contentGroup.GET("", h.ListContents)
		contentGroup.GET("/:id", h.GetContent)
		contentGroup.GET("/slug/:slug", h.GetContentBySlug)
		contentGroup.PUT("/:id", h.UpdateContent)
		contentGroup.DELETE("/:id", h.DeleteContent)
		contentGroup.POST("/:id/like", h.LikeContent)
		contentGroup.DELETE("/:id/like", h.UnlikeContent)
		contentGroup.POST("/:id/favorite", h.FavoriteContent)
		contentGroup.DELETE("/:id/favorite", h.UnfavoriteContent)
	}
}