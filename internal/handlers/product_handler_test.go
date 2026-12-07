package handlers_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/example/product-api/internal/handlers"
	"github.com/example/product-api/internal/models"
	"github.com/example/product-api/internal/repositories"
	"github.com/example/product-api/internal/routes"
	"github.com/example/product-api/internal/services"
	"github.com/gin-gonic/gin"
)

type fakeService struct {
	createResult models.Product
	createError  error
	getError     error
	deleteError  error
}

func (f *fakeService) Create(context.Context, models.ProductInput) (models.Product, error) {
	return f.createResult, f.createError
}
func (f *fakeService) List(context.Context, string) ([]models.Product, error) {
	return []models.Product{}, nil
}
func (f *fakeService) GetByID(context.Context, int64) (models.Product, error) {
	return models.Product{}, f.getError
}
func (f *fakeService) Update(context.Context, int64, models.ProductInput) (models.Product, error) {
	return models.Product{}, nil
}
func (f *fakeService) Delete(context.Context, int64) error { return f.deleteError }

func request(t *testing.T, service services.ProductService, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	gin.SetMode(gin.TestMode)
	router := routes.New(handlers.NewProductHandler(service))
	recorder := httptest.NewRecorder()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(recorder, req)
	return recorder
}

func TestCreateReturns201(t *testing.T) {
	service := &fakeService{createResult: models.Product{
		ID: 1, Name: "Keyboard", Price: 49.95, Quantity: 0, CreatedAt: time.Now(), UpdatedAt: time.Now(),
	}}
	response := request(t, service, http.MethodPost, "/products", `{"name":"Keyboard","price":49.95,"quantity":0}`)
	if response.Code != http.StatusCreated {
		t.Fatalf("status = %d, body = %s", response.Code, response.Body.String())
	}
}

func TestCreateRejectsUnknownJSONField(t *testing.T) {
	response := request(t, &fakeService{}, http.MethodPost, "/products", `{"name":"Keyboard","price":49.95,"quantity":1,"unexpected":true}`)
	if response.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, body = %s", response.Code, response.Body.String())
	}
}

func TestInvalidIDReturns400(t *testing.T) {
	response := request(t, &fakeService{}, http.MethodGet, "/products/nope", "")
	if response.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, body = %s", response.Code, response.Body.String())
	}
}

func TestMissingProductReturns404(t *testing.T) {
	response := request(t, &fakeService{getError: repositories.ErrProductNotFound}, http.MethodGet, "/products/99", "")
	if response.Code != http.StatusNotFound {
		t.Fatalf("status = %d, body = %s", response.Code, response.Body.String())
	}
}

func TestUnexpectedCreateErrorReturns500(t *testing.T) {
	response := request(t, &fakeService{createError: errors.New("database offline")}, http.MethodPost, "/products", `{"name":"Keyboard","price":49.95,"quantity":1}`)
	if response.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, body = %s", response.Code, response.Body.String())
	}
}

func TestDeleteReturnsAssignmentMessage(t *testing.T) {
	response := request(t, &fakeService{}, http.MethodDelete, "/products/1", "")
	if response.Code != http.StatusOK || !strings.Contains(response.Body.String(), "product deleted successfully") {
		t.Fatalf("status = %d, body = %s", response.Code, response.Body.String())
	}
}
