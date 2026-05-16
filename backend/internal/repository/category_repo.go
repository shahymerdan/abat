package repository

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/user/fashion-shop/backend/internal/domain"
)

type categoryRepo struct{ db *sql.DB }

func NewCategoryRepo(db *sql.DB) domain.CategoryRepository {
	return &categoryRepo{db: db}
}

func slugify(name string) string {
	return strings.ToLower(strings.ReplaceAll(strings.TrimSpace(name), " ", "-"))
}

func (r *categoryRepo) Create(ctx context.Context, req domain.CreateCategoryRequest) (*domain.Category, error) {
	id := uuid.New().String()
	slug := slugify(req.Name)
	var c domain.Category
	err := r.db.QueryRowContext(ctx, `
		INSERT INTO categories (id, name, slug, parent_id, image_url, sort_order)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, name, slug, parent_id, image_url, sort_order, created_at, updated_at`,
		id, req.Name, slug, req.ParentID, req.ImageURL, req.SortOrder,
	).Scan(&c.ID, &c.Name, &c.Slug, &c.ParentID, &c.ImageURL, &c.SortOrder, &c.CreatedAt, &c.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("create category: %w", err)
	}
	return &c, nil
}

func (r *categoryRepo) List(ctx context.Context) ([]domain.Category, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, name, slug, parent_id, image_url, sort_order, created_at, updated_at
		FROM categories ORDER BY sort_order, name`)
	if err != nil {
		return nil, fmt.Errorf("list categories: %w", err)
	}
	defer rows.Close()
	var cats []domain.Category
	for rows.Next() {
		var c domain.Category
		if err := rows.Scan(&c.ID, &c.Name, &c.Slug, &c.ParentID, &c.ImageURL, &c.SortOrder, &c.CreatedAt, &c.UpdatedAt); err != nil {
			return nil, err
		}
		cats = append(cats, c)
	}
	return cats, rows.Err()
}

func (r *categoryRepo) GetBySlug(ctx context.Context, slug string) (*domain.Category, error) {
	var c domain.Category
	err := r.db.QueryRowContext(ctx, `
		SELECT id, name, slug, parent_id, image_url, sort_order, created_at, updated_at
		FROM categories WHERE slug = $1`, slug,
	).Scan(&c.ID, &c.Name, &c.Slug, &c.ParentID, &c.ImageURL, &c.SortOrder, &c.CreatedAt, &c.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get category: %w", err)
	}
	return &c, nil
}

func (r *categoryRepo) Delete(ctx context.Context, id string) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM categories WHERE id = $1`, id)
	return err
}
