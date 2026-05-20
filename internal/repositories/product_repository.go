package repositories

import (
	"fmt"
	"sync"
	"time"

	"backend-assignment/internal/models"

	"github.com/google/uuid"
)

// ProductRepository provides thread-safe in-memory storage for products.
// KEY DESIGN: metadata and media are stored in SEPARATE maps so the list
// endpoint never touches the heavy media arrays.
type ProductRepository struct {
	mu       sync.RWMutex
	metadata map[string]*models.ProductMetadata // id -> lightweight metadata
	media    map[string]*models.ProductMedia    // id -> heavy media arrays
	skuIndex map[string]string                  // sku -> product id (uniqueness)
	order    []string                           // insertion-ordered IDs for pagination
}

// NewProductRepository creates a new empty product repository.
func NewProductRepository() *ProductRepository {
	return &ProductRepository{
		metadata: make(map[string]*models.ProductMetadata),
		media:    make(map[string]*models.ProductMedia),
		skuIndex: make(map[string]string),
		order:    make([]string, 0),
	}
}

// Create stores a new product. Returns error if SKU is duplicate.
func (r *ProductRepository) Create(name, sku string, imageURLs, videoURLs []string) (*models.Product, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.skuIndex[sku]; exists {
		return nil, fmt.Errorf("product with SKU '%s' already exists", sku)
	}

	id := uuid.New().String()
	now := time.Now().UTC()

	// Ensure non-nil slices for consistent JSON serialization
	if imageURLs == nil {
		imageURLs = []string{}
	}
	if videoURLs == nil {
		videoURLs = []string{}
	}

	thumbnail := ""
	if len(imageURLs) > 0 {
		thumbnail = imageURLs[0]
	}

	// Store metadata separately from media
	r.metadata[id] = &models.ProductMetadata{
		ID:           id,
		Name:         name,
		SKU:          sku,
		ImageCount:   len(imageURLs),
		VideoCount:   len(videoURLs),
		ThumbnailURL: thumbnail,
		CreatedAt:    now,
	}

	r.media[id] = &models.ProductMedia{
		ImageURLs: imageURLs,
		VideoURLs: videoURLs,
	}

	r.skuIndex[sku] = id
	r.order = append(r.order, id)

	return r.assembleProduct(id), nil
}

// List returns a paginated slice of product metadata WITHOUT loading media arrays.
// This is the critical optimization: with 1000 products × 10 images, this only
// accesses the 'limit' number of lightweight metadata objects.
func (r *ProductRepository) List(limit, offset int) ([]models.ProductMetadata, int) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	total := len(r.order)
	if offset >= total {
		return []models.ProductMetadata{}, total
	}

	end := offset + limit
	if end > total {
		end = total
	}

	items := make([]models.ProductMetadata, 0, end-offset)
	for _, id := range r.order[offset:end] {
		if meta, ok := r.metadata[id]; ok {
			items = append(items, *meta)
		}
	}
	return items, total
}

// GetByID returns the full product including all media arrays.
func (r *ProductRepository) GetByID(id string) (*models.Product, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	if _, ok := r.metadata[id]; !ok {
		return nil, fmt.Errorf("product with ID '%s' not found", id)
	}
	return r.assembleProduct(id), nil
}

// AddMedia appends media URLs to an existing product and updates metadata counts.
func (r *ProductRepository) AddMedia(id string, imageURLs, videoURLs []string) (*models.Product, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	meta, ok := r.metadata[id]
	if !ok {
		return nil, fmt.Errorf("product with ID '%s' not found", id)
	}

	m := r.media[id]
	if len(imageURLs) > 0 {
		m.ImageURLs = append(m.ImageURLs, imageURLs...)
		meta.ImageCount = len(m.ImageURLs)
		if meta.ThumbnailURL == "" {
			meta.ThumbnailURL = imageURLs[0]
		}
	}
	if len(videoURLs) > 0 {
		m.VideoURLs = append(m.VideoURLs, videoURLs...)
		meta.VideoCount = len(m.VideoURLs)
	}

	return r.assembleProduct(id), nil
}

// Count returns total number of products.
func (r *ProductRepository) Count() int {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return len(r.order)
}

// assembleProduct combines metadata and media into a full Product.
// Must be called with lock held.
func (r *ProductRepository) assembleProduct(id string) *models.Product {
	meta := r.metadata[id]
	m := r.media[id]
	return &models.Product{
		ID:           meta.ID,
		Name:         meta.Name,
		SKU:          meta.SKU,
		ImageURLs:    m.ImageURLs,
		VideoURLs:    m.VideoURLs,
		ImageCount:   meta.ImageCount,
		VideoCount:   meta.VideoCount,
		ThumbnailURL: meta.ThumbnailURL,
		CreatedAt:    meta.CreatedAt,
	}
}
