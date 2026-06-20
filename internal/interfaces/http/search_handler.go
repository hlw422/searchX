package http

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/searchx/searchx/internal/domain/search"
	"github.com/searchx/searchx/pkg/utils"
)

type SearchHandler struct {
	searchService search.Service
}

func NewSearchHandler(searchService search.Service) *SearchHandler {
	return &SearchHandler{
		searchService: searchService,
	}
}

// Search handles search requests
func (h *SearchHandler) Search(c *gin.Context) {
	var req search.SearchRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "Invalid request body")
		return
	}

	// Get user ID from context (if authenticated)
	if userID, exists := c.Get("user_id"); exists {
		req.UserID = userID.(int64)
	}

	// Get session ID from cookie
	sessionID, _ := c.Cookie("session_id")
	req.SessionID = sessionID

	// Get IP address
	req.IPAddress = c.ClientIP()

	// Set source
	req.Source = "web"

	result, err := h.searchService.Search(c.Request.Context(), &req)
	if err != nil {
		utils.InternalError(c, "Search failed")
		return
	}

	utils.Success(c, result)
}

// Suggest handles search suggestion requests
func (h *SearchHandler) Suggest(c *gin.Context) {
	prefix := c.Query("q")
	if prefix == "" {
		utils.BadRequest(c, "Query parameter 'q' is required")
		return
	}

	sizeStr := c.DefaultQuery("size", "10")
	size, err := strconv.Atoi(sizeStr)
	if err != nil || size <= 0 {
		size = 10
	}

	suggestions, err := h.searchService.Suggest(c.Request.Context(), prefix, size)
	if err != nil {
		utils.InternalError(c, "Failed to get suggestions")
		return
	}

	utils.Success(c, suggestions)
}

// RecordClick handles click recording
func (h *SearchHandler) RecordClick(c *gin.Context) {
	var req search.ClickRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "Invalid request body")
		return
	}

	// Get user ID from context (if authenticated)
	if userID, exists := c.Get("user_id"); exists {
		req.UserID = userID.(int64)
	}

	if err := h.searchService.RecordClick(c.Request.Context(), &req); err != nil {
		utils.InternalError(c, "Failed to record click")
		return
	}

	utils.Success(c, nil)
}

// GetSearchHistory handles search history requests
func (h *SearchHandler) GetSearchHistory(c *gin.Context) {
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

	histories, total, err := h.searchService.GetSearchHistory(c.Request.Context(), userID.(int64), page, size)
	if err != nil {
		utils.InternalError(c, "Failed to get search history")
		return
	}

	utils.SuccessPaginated(c, histories, total, page, size)
}

// GetHotKeywords handles hot keywords requests
func (h *SearchHandler) GetHotKeywords(c *gin.Context) {
	period := c.DefaultQuery("period", "daily")
	limitStr := c.DefaultQuery("limit", "10")
	limit, _ := strconv.Atoi(limitStr)
	if limit <= 0 {
		limit = 10
	}

	keywords, err := h.searchService.GetHotKeywords(c.Request.Context(), period, limit)
	if err != nil {
		utils.InternalError(c, "Failed to get hot keywords")
		return
	}

	utils.Success(c, keywords)
}

// ClearSearchHistory handles clear search history requests
func (h *SearchHandler) ClearSearchHistory(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		utils.Unauthorized(c, "Authentication required")
		return
	}

	if err := h.searchService.ClearSearchHistory(c.Request.Context(), userID.(int64)); err != nil {
		utils.InternalError(c, "Failed to clear search history")
		return
	}

	utils.SuccessWithMessage(c, "Search history cleared", nil)
}

// RegisterRoutes registers search routes
func (h *SearchHandler) RegisterRoutes(router *gin.RouterGroup) {
	searchGroup := router.Group("/search")
	{
		searchGroup.POST("", h.Search)
		searchGroup.GET("/suggest", h.Suggest)
		searchGroup.POST("/click", h.RecordClick)
		searchGroup.GET("/history", h.GetSearchHistory)
		searchGroup.GET("/hot-keywords", h.GetHotKeywords)
		searchGroup.DELETE("/history", h.ClearSearchHistory)
	}
}