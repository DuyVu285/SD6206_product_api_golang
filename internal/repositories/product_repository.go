package repositories

import (
	"context"
	"errors"

	"github.com/DuyVu285/SD6206_product_api_golang/internal/models"
)

var ErrProductNotFound = errors.New("product not found")

type ProductRepository interface {
	Create(context.Context, models.ProductValues) (models.Product, error)
	List(context.Context, string) ([]models.Product, error)
	GetByID(context.Context, int64) (models.Product, error)
	Update(context.Context, int64, models.ProductValues) (models.Product, error)
	Delete(context.Context, int64) error
}
