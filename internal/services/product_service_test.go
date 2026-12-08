package services

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/DuyVu285/SD6206_product_api_golang/internal/models"
)

type fakeRepository struct {
	created models.ProductValues
}

func (f *fakeRepository) Create(_ context.Context, input models.ProductValues) (models.Product, error) {
	f.created = input
	return models.Product{Name: input.Name, Description: input.Description, Quantity: input.Quantity}, nil
}
func (f *fakeRepository) List(context.Context, string) ([]models.Product, error) {
	return []models.Product{}, nil
}
func (f *fakeRepository) GetByID(context.Context, int64) (models.Product, error) {
	return models.Product{}, nil
}
func (f *fakeRepository) Update(context.Context, int64, models.ProductValues) (models.Product, error) {
	return models.Product{}, nil
}
func (f *fakeRepository) Delete(context.Context, int64) error { return nil }

func intPointer(value int64) *int64 { return &value }

func TestCreateNormalizesInputAndAcceptsZeroQuantity(t *testing.T) {
	repository := &fakeRepository{}
	service := NewProductService(repository)

	product, err := service.Create(context.Background(), models.ProductInput{
		Name: "  Keyboard  ", Price: json.RawMessage("49.95"), Quantity: intPointer(0),
	})
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if product.Name != "Keyboard" || product.Description != "" || product.Quantity != 0 || repository.created.PriceCents != 4995 {
		t.Fatalf("Create() product = %#v", product)
	}
}

func TestCreateRejectsInvalidInput(t *testing.T) {
	tests := []struct {
		name  string
		input models.ProductInput
	}{
		{name: "short name", input: models.ProductInput{Name: "ab", Price: json.RawMessage("1"), Quantity: intPointer(1)}},
		{name: "long name", input: models.ProductInput{Name: strings.Repeat("界", 256), Price: json.RawMessage("1"), Quantity: intPointer(1)}},
		{name: "zero price", input: models.ProductInput{Name: "valid", Price: json.RawMessage("0"), Quantity: intPointer(1)}},
		{name: "missing quantity", input: models.ProductInput{Name: "valid", Price: json.RawMessage("1")}},
		{name: "negative quantity", input: models.ProductInput{Name: "valid", Price: json.RawMessage("1"), Quantity: intPointer(-1)}},
		{name: "quantity overflow", input: models.ProductInput{Name: "valid", Price: json.RawMessage("1"), Quantity: intPointer(2147483648)}},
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

func TestParsePriceCents(t *testing.T) {
	for _, tc := range []struct {
		price string
		cents int64
	}{
		{"0.01", 1},
		{"1.230", 123},
		{"123e-2", 123},
		{"9999999999.99", 999999999999},
		{"0.001", 0},
		{"1.234", 0},
		{"10000000000", 0},
		{"9999999999.990000001", 0},
		{`"1.23"`, 0},
		{"null", 0},
	} {
		t.Run(tc.price, func(t *testing.T) {
			cents, err := parsePriceCents(tc.price)
			if tc.cents == 0 {
				if !errors.Is(err, ErrValidation) {
					t.Fatalf("price %s: want validation error, got %v", tc.price, err)
				}
			} else if cents != tc.cents || err != nil {
				t.Fatalf("price %s: got %d, %v, want %d cents", tc.price, cents, err, tc.cents)
			}
		})
	}
}
