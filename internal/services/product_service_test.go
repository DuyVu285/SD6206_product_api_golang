package services

import (
	"context"
	"errors"
	"testing"

	"github.com/example/product-api/internal/models"
)

type fakeRepository struct {
	created models.ProductInput
}

func (f *fakeRepository) Create(_ context.Context, input models.ProductInput) (models.Product, error) {
	f.created = input
	return models.Product{Name: input.Name, Description: *input.Description, Price: input.Price, Quantity: *input.Quantity}, nil
}
func (f *fakeRepository) List(context.Context, string) ([]models.Product, error) {
	return []models.Product{}, nil
}
func (f *fakeRepository) GetByID(context.Context, int64) (models.Product, error) {
	return models.Product{}, nil
}
func (f *fakeRepository) Update(context.Context, int64, models.ProductInput) (models.Product, error) {
	return models.Product{}, nil
}
func (f *fakeRepository) Delete(context.Context, int64) error { return nil }

func intPointer(value int) *int { return &value }

func TestCreateNormalizesInputAndAcceptsZeroQuantity(t *testing.T) {
	repository := &fakeRepository{}
	service := NewProductService(repository)

	product, err := service.Create(context.Background(), models.ProductInput{
		Name: "  Keyboard  ", Price: 49.95, Quantity: intPointer(0),
	})
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if product.Name != "Keyboard" || product.Description != "" || product.Quantity != 0 {
		t.Fatalf("Create() product = %#v", product)
	}
}

func TestCreateRejectsInvalidInput(t *testing.T) {
	tests := []struct {
		name  string
		input models.ProductInput
	}{
		{name: "short name", input: models.ProductInput{Name: "ab", Price: 1, Quantity: intPointer(1)}},
		{name: "zero price", input: models.ProductInput{Name: "valid", Price: 0, Quantity: intPointer(1)}},
		{name: "missing quantity", input: models.ProductInput{Name: "valid", Price: 1}},
		{name: "negative quantity", input: models.ProductInput{Name: "valid", Price: 1, Quantity: intPointer(-1)}},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			service := NewProductService(&fakeRepository{})
			_, err := service.Create(context.Background(), test.input)
			if !errors.Is(err, ErrValidation) {
				t.Fatalf("Create() error = %v, want ErrValidation", err)
			}
		})
	}
}
