package handlers

import (
	"net/http"

	"backend-assignment/internal/models"
	"backend-assignment/internal/services"
	"backend-assignment/internal/utils"

	"github.com/gin-gonic/gin"
)

// RateLimiterHandler handles rate-limiting HTTP endpoints.
type RateLimiterHandler struct {
	service *services.RateLimiterService
}

// NewRateLimiterHandler creates a new rate limiter handler.
func NewRateLimiterHandler(service *services.RateLimiterService) *RateLimiterHandler {
	return &RateLimiterHandler{service: service}
}

// HandleRequest handles POST /request
func (h *RateLimiterHandler) HandleRequest(c *gin.Context) {
	var req models.RateLimitRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ValidationErrorResponse(c, "Invalid request body: "+err.Error())
		return
	}

	accepted, rejected, err := h.service.ProcessRequest(req)
	if err != nil {
		utils.ValidationErrorResponse(c, err.Error())
		return
	}

	if rejected != nil {
		utils.ErrorResponse(c, http.StatusTooManyRequests, rejected.Message)
		return
	}

	utils.SuccessResponse(c, http.StatusOK, accepted.Message, accepted)
}

// GetStats handles GET /stats
func (h *RateLimiterHandler) GetStats(c *gin.Context) {
	stats := h.service.GetStats()
	utils.SuccessResponse(c, http.StatusOK, "Stats retrieved successfully", stats)
}
