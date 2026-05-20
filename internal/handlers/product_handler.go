package handlers

import (
	"net/http"
	"strconv"

	"backend-assignment/internal/models"
	"backend-assignment/internal/services"
	"backend-assignment/internal/utils"

	"github.com/gin-gonic/gin"
)

// ProductHandler handles all product-related HTTP endpoints.
type ProductHandler struct {
	service *services.ProductService
}

// NewProductHandler creates a new product handler.
func NewProductHandler(service *services.ProductService) *ProductHandler {
	return &ProductHandler{service: service}
}

// CreateProduct handles POST /products
func (h *ProductHandler) CreateProduct(c *gin.Context) {
	var req models.CreateProductRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ValidationErrorResponse(c, "Invalid request body: "+err.Error())
		return
	}

	product, err := h.service.CreateProduct(req)
	if err != nil {
		errMsg := err.Error()
		// Distinguish between validation errors and duplicate SKU
		if contains(errMsg, "already exists") {
			utils.ErrorResponse(c, http.StatusConflict, errMsg)
			return
		}
		utils.ValidationErrorResponse(c, errMsg)
		return
	}

	utils.SuccessResponse(c, http.StatusCreated, "Product created successfully", product)
}

// ListProducts handles GET /products
func (h *ProductHandler) ListProducts(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))

	items, total := h.service.ListProducts(limit, offset)

	// Re-clamp for response (service already clamped)
	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}
	if offset < 0 {
		offset = 0
	}

	utils.PaginatedSuccessResponse(c, items, total, limit, offset)
}

// GetProduct handles GET /products/:id
func (h *ProductHandler) GetProduct(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		utils.ValidationErrorResponse(c, "product ID is required")
		return
	}

	product, err := h.service.GetProduct(id)
	if err != nil {
		utils.ErrorResponse(c, http.StatusNotFound, err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Product retrieved successfully", product)
}

// AddMedia handles POST /products/:id/media
func (h *ProductHandler) AddMedia(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		utils.ValidationErrorResponse(c, "product ID is required")
		return
	}

	var req models.AddMediaRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ValidationErrorResponse(c, "Invalid request body: "+err.Error())
		return
	}

	product, err := h.service.AddMedia(id, req)
	if err != nil {
		errMsg := err.Error()
		if contains(errMsg, "not found") {
			utils.ErrorResponse(c, http.StatusNotFound, errMsg)
			return
		}
		utils.ValidationErrorResponse(c, errMsg)
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Media added successfully", product)
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && searchString(s, substr)
}

func searchString(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
