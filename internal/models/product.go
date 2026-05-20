package models

import "time"

// ProductMetadata stores lightweight product info for list queries.
// This is the KEY optimization: media arrays are stored separately so the
// list endpoint never loads or serializes thousands of URLs.
type ProductMetadata struct {
	ID           string    `json:"id"`
	Name         string    `json:"name"`
	SKU          string    `json:"sku"`
	ImageCount   int       `json:"image_count"`
	VideoCount   int       `json:"video_count"`
	ThumbnailURL string    `json:"thumbnail_url"`
	CreatedAt    time.Time `json:"created_at"`
}

// ProductMedia stores the heavy media URL arrays separately from metadata.
type ProductMedia struct {
	ImageURLs []string `json:"image_urls"`
	VideoURLs []string `json:"video_urls"`
}

// Product represents the full product with all data (used in detail endpoint).
type Product struct {
	ID           string    `json:"id"`
	Name         string    `json:"name"`
	SKU          string    `json:"sku"`
	ImageURLs    []string  `json:"image_urls"`
	VideoURLs    []string  `json:"video_urls"`
	ImageCount   int       `json:"image_count"`
	VideoCount   int       `json:"video_count"`
	ThumbnailURL string    `json:"thumbnail_url"`
	CreatedAt    time.Time `json:"created_at"`
}

// CreateProductRequest is the request body for POST /products.
type CreateProductRequest struct {
	Name      string   `json:"name" validate:"required"`
	SKU       string   `json:"sku" validate:"required"`
	ImageURLs []string `json:"image_urls"`
	VideoURLs []string `json:"video_urls"`
}

// AddMediaRequest is the request body for POST /products/:id/media.
type AddMediaRequest struct {
	ImageURLs []string `json:"image_urls"`
	VideoURLs []string `json:"video_urls"`
}
