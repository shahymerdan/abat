package domain

import (
	"context"
	"time"
)

type Product struct {
	ID          string         `json:"id"`
	Name        string         `json:"name"`
	Slug        string         `json:"slug"`
	Description string         `json:"description"`
	Price       float64        `json:"price"`
	CategoryID  string         `json:"category_id"`
	IsActive    bool           `json:"is_active"`
	Images      []ProductImage `json:"images,omitempty"`
	Variants    []Variant      `json:"variants,omitempty"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
}

type ProductImage struct {
	ID        string `json:"id"`
	ProductID string `json:"product_id"`
	URL       string `json:"url"`
	IsPrimary bool   `json:"is_primary"`
	SortOrder int    `json:"sort_order"`
}

type Variant struct {
	ID        string `json:"id"`
	ProductID string `json:"product_id"`
	Size      string `json:"size"`
	Color     string `json:"color"`
	ColorHex  string `json:"color_hex"`
	Stock     int    `json:"stock"`
	SKU       string `json:"sku"`
}

type CreateProductRequest struct {
	Name        string  `json:"name"`
	Description string  `json:"description"`
	Price       float64 `json:"price"`
	CategoryID  string  `json:"category_id"`
	IsActive    bool    `json:"is_active"`
}

type CreateVariantRequest struct {
	Size     string `json:"size"`
	Color    string `json:"color"`
	ColorHex string `json:"color_hex"`
	Stock    int    `json:"stock"`
	SKU      string `json:"sku"`
}

type ProductFilter struct {
	CategoryID string
	PriceMin   float64
	PriceMax   float64
	Size       string
	Color      string
	Sort       string
	Page       int
	Limit      int
}

type ProductRepository interface {
	Create(ctx context.Context, req CreateProductRequest) (*Product, error)
	List(ctx context.Context, filter ProductFilter) ([]Product, int, error)
	GetBySlug(ctx context.Context, slug string) (*Product, error)
	GetByID(ctx context.Context, id string) (*Product, error)
	Delete(ctx context.Context, id string) error
	AddVariant(ctx context.Context, productID string, req CreateVariantRequest) (*Variant, error)
	DeleteVariant(ctx context.Context, id string) error
	AddImage(ctx context.Context, productID, url string, isPrimary bool) (*ProductImage, error)
	DeleteImage(ctx context.Context, id string) error
}
