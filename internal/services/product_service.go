package services

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/example/product-api/internal/models"
	"github.com/example/product-api/internal/repositories"
)

var ErrValidation = errors.New("validation error")

type ProductService interface {
	Create(context.Context, models.ProductInput) (models.Product, error)
	List(context.Context, string) ([]models.Product, error)
	GetByID(context.Context, int64) (models.Product, error)
	Update(context.Context, int64, models.ProductInput) (models.Product, error)
	Delete(context.Context, int64) error
}

type productService struct {
	repository repositories.ProductRepository
}

func NewProductService(repository repositories.ProductRepository) ProductService {
	return &productService{repository: repository}
}

func normalizeAndValidate(input models.ProductInput) (models.ProductInput, error) {
	input.Name = strings.TrimSpace(input.Name)
	if len([]rune(input.Name)) < 3 {
		return input, fmt.Errorf("%w: name must contain at least 3 characters", ErrValidation)
	}
	if input.Price <= 0 {
		return input, fmt.Errorf("%w: price must be greater than 0", ErrValidation)
	}
	if input.Quantity == nil {
		return input, fmt.Errorf("%w: quantity is required", ErrValidation)
	}
	if *input.Quantity < 0 {
		return input, fmt.Errorf("%w: quantity must be 0 or greater", ErrValidation)
	}
	if input.Description == nil {
		empty := ""
		input.Description = &empty
	} else {
		trimmed := strings.TrimSpace(*input.Description)
		input.Description = &trimmed
	}
	return input, nil
}

func (s *productService) Create(ctx context.Context, input models.ProductInput) (models.Product, error) {
	valid, err := normalizeAndValidate(input)
	if err != nil {
		return models.Product{}, err
	}
	return s.repository.Create(ctx, valid)
}

func (s *productService) List(ctx context.Context, keyword string) ([]models.Product, error) {
	return s.repository.List(ctx, strings.TrimSpace(keyword))
}

func (s *productService) GetByID(ctx context.Context, id int64) (models.Product, error) {
	return s.repository.GetByID(ctx, id)
}

func (s *productService) Update(ctx context.Context, id int64, input models.ProductInput) (models.Product, error) {
	valid, err := normalizeAndValidate(input)
	if err != nil {
		return models.Product{}, err
	}
	return s.repository.Update(ctx, id, valid)
}

func (s *productService) Delete(ctx context.Context, id int64) error {
	return s.repository.Delete(ctx, id)
}
