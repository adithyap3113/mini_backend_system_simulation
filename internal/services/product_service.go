package services

import (
	"backend-assignment/internal/models"
	"backend-assignment/internal/repositories"
	"backend-assignment/internal/validators"
)

// ProductService encapsulates product business logic.
type ProductService struct {
	repo *repositories.ProductRepository
}

// NewProductService creates a new product service.
func NewProductService(repo *repositories.ProductRepository) *ProductService {
	return &ProductService{repo: repo}
}

// CreateProduct validates input and creates a new product.
func (s *ProductService) CreateProduct(req models.CreateProductRequest) (*models.Product, error) {
	if err := validators.ValidateCreateProduct(req.Name, req.SKU, req.ImageURLs, req.VideoURLs); err != nil {
		return nil, err
	}
	return s.repo.Create(req.Name, req.SKU, req.ImageURLs, req.VideoURLs)
}

// ListProducts returns a paginated list of lightweight product metadata.
func (s *ProductService) ListProducts(limit, offset int) ([]models.ProductMetadata, int) {
	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}
	if offset < 0 {
		offset = 0
	}
	return s.repo.List(limit, offset)
}

// GetProduct returns the full product by ID.
func (s *ProductService) GetProduct(id string) (*models.Product, error) {
	return s.repo.GetByID(id)
}

// AddMedia validates and appends media URLs to an existing product.
func (s *ProductService) AddMedia(id string, req models.AddMediaRequest) (*models.Product, error) {
	if err := validators.ValidateAddMedia(req.ImageURLs, req.VideoURLs); err != nil {
		return nil, err
	}
	return s.repo.AddMedia(id, req.ImageURLs, req.VideoURLs)
}
