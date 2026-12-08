package services

import (
	"context"
	"errors"
	"fmt"
	"math"
	"math/big"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/DuyVu285/SD6206_product_api_golang/internal/models"
	"github.com/DuyVu285/SD6206_product_api_golang/internal/repositories"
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

func parsePriceCents(price string) (int64, error) {
	const maxPriceCents = 999999999999 // PostgreSQL NUMERIC(12,2)
	// Bound the magnitude before parsing scientific notation exactly.
	value, err := strconv.ParseFloat(price, 64)
	if err != nil || !(value >= 0.01 && value <= float64(maxPriceCents)/100) {
		return 0, fmt.Errorf("%w: price must be a number between 0.01 and 9999999999.99", ErrValidation)
	}
	cents, ok := new(big.Rat).SetString(price)
	if !ok {
		return 0, fmt.Errorf("%w: price must be a number", ErrValidation)
	}
	cents.Mul(cents, big.NewRat(100, 1))
	if !cents.IsInt() {
		return 0, fmt.Errorf("%w: price must be a multiple of 0.01", ErrValidation)
	}
	return cents.Num().Int64(), nil
}

func normalizeAndValidate(input models.ProductInput) (models.ProductValues, error) {
	var values models.ProductValues
	values.Name = strings.TrimSpace(input.Name)
	if length := utf8.RuneCountInString(values.Name); length < 3 || length > 255 {
		return values, fmt.Errorf("%w: name must contain 3 to 255 characters", ErrValidation)
	}
	values.Description = strings.TrimSpace(input.Description)
	if strings.ContainsRune(values.Name, 0) || strings.ContainsRune(values.Description, 0) {
		return values, fmt.Errorf("%w: name and description must not contain null characters", ErrValidation)
	}
	priceCents, err := parsePriceCents(string(input.Price))
	if err != nil {
		return values, err
	}
	values.PriceCents = priceCents
	if input.Quantity == nil {
		return values, fmt.Errorf("%w: quantity is required", ErrValidation)
	}
	if *input.Quantity < 0 || *input.Quantity > math.MaxInt32 {
		return values, fmt.Errorf("%w: quantity must be between 0 and %d", ErrValidation, math.MaxInt32)
	}
	values.Quantity = int32(*input.Quantity)
	return values, nil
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
