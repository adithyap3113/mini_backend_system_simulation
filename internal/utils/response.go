package utils

import (
	"net/http"

	"backend-assignment/internal/models"

	"github.com/gin-gonic/gin"
)

// SuccessResponse sends a standardized success JSON response.
func SuccessResponse(c *gin.Context, statusCode int, message string, data interface{}) {
	reqID, _ := c.Get("request_id")
	c.JSON(statusCode, models.APIResponse{
		Success:   true,
		Message:   message,
		Data:      data,
		RequestID: reqIDToString(reqID),
	})
}

// ErrorResponse sends a standardized error JSON response.
func ErrorResponse(c *gin.Context, statusCode int, errMsg string) {
	reqID, _ := c.Get("request_id")
	c.JSON(statusCode, models.APIResponse{
		Success:   false,
		Error:     errMsg,
		RequestID: reqIDToString(reqID),
	})
}

// ValidationErrorResponse sends a 400 response for validation failures.
func ValidationErrorResponse(c *gin.Context, errMsg string) {
	ErrorResponse(c, http.StatusBadRequest, errMsg)
}

// PaginatedSuccessResponse sends a paginated success response.
func PaginatedSuccessResponse(c *gin.Context, items interface{}, total, limit, offset int) {
	reqID, _ := c.Get("request_id")
	c.JSON(http.StatusOK, models.APIResponse{
		Success: true,
		Data: models.PaginatedResponse{
			Items:   items,
			Total:   total,
			Limit:   limit,
			Offset:  offset,
			HasMore: offset+limit < total,
		},
		RequestID: reqIDToString(reqID),
	})
}

func reqIDToString(v interface{}) string {
	if v == nil {
		return ""
	}
	if s, ok := v.(string); ok {
		return s
	}
	return ""
}
