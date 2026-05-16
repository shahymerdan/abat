package domain

import (
	"context"
	"time"
)

type Category struct {
	ID        string     `json:"id"`
	Name      string     `json:"name"`
	Slug      string     `json:"slug"`
	ParentID  *string    `json:"parent_id"`
	ImageURL  *string    `json:"image_url"`
	SortOrder int        `json:"sort_order"`
	Children  []Category `json:"children,omitempty"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
}

type CreateCategoryRequest struct {
	Name      string  `json:"name"`
	ParentID  *string `json:"parent_id"`
	ImageURL  *string `json:"image_url"`
	SortOrder int     `json:"sort_order"`
}

type CategoryRepository interface {
	Create(ctx context.Context, req CreateCategoryRequest) (*Category, error)
	List(ctx context.Context) ([]Category, error)
	GetBySlug(ctx context.Context, slug string) (*Category, error)
	Delete(ctx context.Context, id string) error
}
