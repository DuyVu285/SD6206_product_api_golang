package repositories

import (
	"context"
	"errors"

	"github.com/example/product-api/internal/models"
)

var ErrProductNotFound = errors.New("product not found")

type ProductRepository interface {
	Create(context.Context, models.ProductInput) (models.Product, error)
	List(context.Context, string) ([]models.Product, error)
	GetByID(context.Context, int64) (models.Product, error)
	Update(context.Context, int64, models.ProductInput) (models.Product, error)
	Delete(context.Context, int64) error
}
