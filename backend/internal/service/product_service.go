package service

import (
	"context"

	"github.com/user/fashion-shop/backend/internal/domain"
)

type ProductService struct {
	repo domain.ProductRepository
}

func NewProductService(repo domain.ProductRepository) *ProductService {
	return &ProductService{repo: repo}
}

func (s *ProductService) Create(ctx context.Context, req domain.CreateProductRequest) (*domain.Product, error) {
	if req.Name == "" || req.Price <= 0 || req.CategoryID == "" {
		return nil, domain.ErrValidation
	}
	return s.repo.Create(ctx, req)
}

func (s *ProductService) List(ctx context.Context, filter domain.ProductFilter) ([]domain.Product, int, error) {
	return s.repo.List(ctx, filter)
}

func (s *ProductService) GetBySlug(ctx context.Context, slug string) (*domain.Product, error) {
	return s.repo.GetBySlug(ctx, slug)
}

func (s *ProductService) GetByID(ctx context.Context, id string) (*domain.Product, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *ProductService) Delete(ctx context.Context, id string) error {
	return s.repo.Delete(ctx, id)
}

func (s *ProductService) AddVariant(ctx context.Context, productID string, req domain.CreateVariantRequest) (*domain.Variant, error) {
	return s.repo.AddVariant(ctx, productID, req)
}

func (s *ProductService) DeleteVariant(ctx context.Context, id string) error {
	return s.repo.DeleteVariant(ctx, id)
}

func (s *ProductService) AddImage(ctx context.Context, productID, url string, isPrimary bool) (*domain.ProductImage, error) {
	return s.repo.AddImage(ctx, productID, url, isPrimary)
}

func (s *ProductService) DeleteImage(ctx context.Context, id string) error {
	return s.repo.DeleteImage(ctx, id)
}
