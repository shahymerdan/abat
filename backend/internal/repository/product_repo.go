package repository

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/user/fashion-shop/backend/internal/domain"
)

type productRepo struct{ db *sql.DB }

func NewProductRepo(db *sql.DB) domain.ProductRepository {
	return &productRepo{db: db}
}

func (r *productRepo) Create(ctx context.Context, req domain.CreateProductRequest) (*domain.Product, error) {
	id := uuid.New().String()
	slug := slugify(req.Name) + "-" + id[:8]
	var p domain.Product
	err := r.db.QueryRowContext(ctx, `
		INSERT INTO products (id, name, slug, description, price, category_id, is_active)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id, name, slug, description, price, category_id, is_active, created_at, updated_at`,
		id, req.Name, slug, req.Description, req.Price, req.CategoryID, req.IsActive,
	).Scan(&p.ID, &p.Name, &p.Slug, &p.Description, &p.Price, &p.CategoryID, &p.IsActive, &p.CreatedAt, &p.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("create product: %w", err)
	}
	return &p, nil
}

func (r *productRepo) List(ctx context.Context, filter domain.ProductFilter) ([]domain.Product, int, error) {
	if filter.Limit == 0 {
		filter.Limit = 20
	}
	if filter.Page == 0 {
		filter.Page = 1
	}
	offset := (filter.Page - 1) * filter.Limit

	where := []string{"p.is_active = true"}
	args := []any{}
	i := 1

	if filter.CategoryID != "" {
		where = append(where, fmt.Sprintf("p.category_id = $%d", i))
		args = append(args, filter.CategoryID)
		i++
	}
	if filter.PriceMin > 0 {
		where = append(where, fmt.Sprintf("p.price >= $%d", i))
		args = append(args, filter.PriceMin)
		i++
	}
	if filter.PriceMax > 0 {
		where = append(where, fmt.Sprintf("p.price <= $%d", i))
		args = append(args, filter.PriceMax)
		i++
	}

	whereClause := "WHERE " + strings.Join(where, " AND ")

	orderBy := "p.created_at DESC"
	if filter.Sort == "price_asc" {
		orderBy = "p.price ASC"
	} else if filter.Sort == "price_desc" {
		orderBy = "p.price DESC"
	}

	// count
	var total int
	countArgs := make([]any, len(args))
	copy(countArgs, args)
	err := r.db.QueryRowContext(ctx,
		fmt.Sprintf("SELECT COUNT(*) FROM products p %s", whereClause),
		countArgs...,
	).Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("count products: %w", err)
	}

	args = append(args, filter.Limit, offset)
	rows, err := r.db.QueryContext(ctx, fmt.Sprintf(`
		SELECT p.id, p.name, p.slug, p.description, p.price, p.category_id, p.is_active, p.created_at, p.updated_at
		FROM products p %s ORDER BY %s LIMIT $%d OFFSET $%d`,
		whereClause, orderBy, i, i+1,
	), args...)
	if err != nil {
		return nil, 0, fmt.Errorf("list products: %w", err)
	}
	defer rows.Close()

	var products []domain.Product
	for rows.Next() {
		var p domain.Product
		if err := rows.Scan(&p.ID, &p.Name, &p.Slug, &p.Description, &p.Price, &p.CategoryID, &p.IsActive, &p.CreatedAt, &p.UpdatedAt); err != nil {
			return nil, 0, err
		}
		// fetch primary image
		var img domain.ProductImage
		err := r.db.QueryRowContext(ctx,
			"SELECT id, product_id, url, is_primary, sort_order FROM product_images WHERE product_id = $1 AND is_primary = true LIMIT 1",
			p.ID,
		).Scan(&img.ID, &img.ProductID, &img.URL, &img.IsPrimary, &img.SortOrder)
		if err == nil {
			p.Images = []domain.ProductImage{img}
		}
		products = append(products, p)
	}
	return products, total, rows.Err()
}

func (r *productRepo) GetBySlug(ctx context.Context, slug string) (*domain.Product, error) {
	var p domain.Product
	err := r.db.QueryRowContext(ctx, `
		SELECT id, name, slug, description, price, category_id, is_active, created_at, updated_at
		FROM products WHERE slug = $1`, slug,
	).Scan(&p.ID, &p.Name, &p.Slug, &p.Description, &p.Price, &p.CategoryID, &p.IsActive, &p.CreatedAt, &p.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get product: %w", err)
	}
	r.loadRelations(ctx, &p)
	return &p, nil
}

func (r *productRepo) GetByID(ctx context.Context, id string) (*domain.Product, error) {
	var p domain.Product
	err := r.db.QueryRowContext(ctx, `
		SELECT id, name, slug, description, price, category_id, is_active, created_at, updated_at
		FROM products WHERE id = $1`, id,
	).Scan(&p.ID, &p.Name, &p.Slug, &p.Description, &p.Price, &p.CategoryID, &p.IsActive, &p.CreatedAt, &p.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get product by id: %w", err)
	}
	r.loadRelations(ctx, &p)
	return &p, nil
}

func (r *productRepo) loadRelations(ctx context.Context, p *domain.Product) {
	// images
	rows, err := r.db.QueryContext(ctx,
		"SELECT id, product_id, url, is_primary, sort_order FROM product_images WHERE product_id = $1 ORDER BY sort_order",
		p.ID)
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var img domain.ProductImage
			if rows.Scan(&img.ID, &img.ProductID, &img.URL, &img.IsPrimary, &img.SortOrder) == nil {
				p.Images = append(p.Images, img)
			}
		}
	}
	// variants
	vrows, err := r.db.QueryContext(ctx,
		"SELECT id, product_id, size, color, color_hex, stock, COALESCE(sku,'') FROM product_variants WHERE product_id = $1",
		p.ID)
	if err == nil {
		defer vrows.Close()
		for vrows.Next() {
			var v domain.Variant
			if vrows.Scan(&v.ID, &v.ProductID, &v.Size, &v.Color, &v.ColorHex, &v.Stock, &v.SKU) == nil {
				p.Variants = append(p.Variants, v)
			}
		}
	}
}

func (r *productRepo) Delete(ctx context.Context, id string) error {
	_, err := r.db.ExecContext(ctx, "DELETE FROM products WHERE id = $1", id)
	return err
}

func (r *productRepo) AddVariant(ctx context.Context, productID string, req domain.CreateVariantRequest) (*domain.Variant, error) {
	id := uuid.New().String()
	var v domain.Variant
	err := r.db.QueryRowContext(ctx, `
		INSERT INTO product_variants (id, product_id, size, color, color_hex, stock, sku)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id, product_id, size, color, color_hex, stock, COALESCE(sku,'')`,
		id, productID, req.Size, req.Color, req.ColorHex, req.Stock, req.SKU,
	).Scan(&v.ID, &v.ProductID, &v.Size, &v.Color, &v.ColorHex, &v.Stock, &v.SKU)
	if err != nil {
		return nil, fmt.Errorf("add variant: %w", err)
	}
	return &v, nil
}

func (r *productRepo) DeleteVariant(ctx context.Context, id string) error {
	_, err := r.db.ExecContext(ctx, "DELETE FROM product_variants WHERE id = $1", id)
	return err
}

func (r *productRepo) AddImage(ctx context.Context, productID, url string, isPrimary bool) (*domain.ProductImage, error) {
	id := uuid.New().String()
	var img domain.ProductImage
	err := r.db.QueryRowContext(ctx, `
		INSERT INTO product_images (id, product_id, url, is_primary, sort_order)
		VALUES ($1, $2, $3, $4, (SELECT COALESCE(MAX(sort_order),0)+1 FROM product_images WHERE product_id = $2))
		RETURNING id, product_id, url, is_primary, sort_order`,
		id, productID, url, isPrimary,
	).Scan(&img.ID, &img.ProductID, &img.URL, &img.IsPrimary, &img.SortOrder)
	if err != nil {
		return nil, fmt.Errorf("add image: %w", err)
	}
	return &img, nil
}

func (r *productRepo) DeleteImage(ctx context.Context, id string) error {
	_, err := r.db.ExecContext(ctx, "DELETE FROM product_images WHERE id = $1", id)
	return err
}
