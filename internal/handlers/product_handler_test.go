package handlers_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/DuyVu285/SD6206_product_api_golang/internal/handlers"
	"github.com/DuyVu285/SD6206_product_api_golang/internal/models"
	"github.com/DuyVu285/SD6206_product_api_golang/internal/repositories"
	"github.com/DuyVu285/SD6206_product_api_golang/internal/routes"
	"github.com/DuyVu285/SD6206_product_api_golang/internal/services"
	"github.com/gin-gonic/gin"
)

type fakeService struct {
	createResult models.Product
	createError  error
	getError     error
	deleteError  error
	listError    error
	updateError  error
}

func (f *fakeService) Create(context.Context, models.ProductInput) (models.Product, error) {
	return f.createResult, f.createError
}
func (f *fakeService) List(context.Context, string) ([]models.Product, error) {
	return []models.Product{}, f.listError
}
func (f *fakeService) GetByID(context.Context, int64) (models.Product, error) {
	return models.Product{}, f.getError
}
func (f *fakeService) Update(context.Context, int64, models.ProductInput) (models.Product, error) {
	return models.Product{}, f.updateError
}
func (f *fakeService) Delete(context.Context, int64) error { return f.deleteError }

func request(t *testing.T, service services.ProductService, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	gin.SetMode(gin.TestMode)
	router := routes.New(handlers.NewProductHandler(service))
	return serveRequest(router, method, path, body)
}

func serveRequest(router http.Handler, method, path, body string) *httptest.ResponseRecorder {
	recorder := httptest.NewRecorder()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(recorder, req)
	return recorder
}

func TestCreateReturns201(t *testing.T) {
	service := &fakeService{createResult: models.Product{
		ID: 1, Name: "Keyboard", Price: json.Number("49.95"), Quantity: 0, CreatedAt: time.Now(), UpdatedAt: time.Now(),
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
	assertMessage(t, response, "internal server error")
}

func assertMessage(t *testing.T, response *httptest.ResponseRecorder, want string) {
	t.Helper()
	var result map[string]string
	if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil || len(result) != 1 || result["message"] != want {
		t.Fatalf("body = %s, want message %q", response.Body.String(), want)
	}
}

func TestProductErrorResponses(t *testing.T) {
	for _, tc := range []struct {
		name, method, path, message string
		service                     fakeService
		status                      int
	}{
		{"list failed", "GET", "/products", "internal server error", fakeService{listError: errors.New("database offline")}, 500},
		{"update missing", "PUT", "/products/99", "product not found", fakeService{updateError: repositories.ErrProductNotFound}, 404},
		{"delete missing", "DELETE", "/products/99", "product not found", fakeService{deleteError: repositories.ErrProductNotFound}, 404},
	} {
		t.Run(tc.name, func(t *testing.T) {
			response := request(t, &tc.service, tc.method, tc.path, `{"name":"Keyboard","price":1,"quantity":0}`)
			if response.Code != tc.status {
				t.Fatalf("status = %d, want %d, body = %s", response.Code, tc.status, response.Body.String())
			}
			assertMessage(t, response, tc.message)
		})
	}
}

func TestWriteRejectsOutOfSchemaInput(t *testing.T) {
	// Invalid input must be rejected before it reaches a repository.
	service := services.NewProductService(nil)
	for _, endpoint := range []struct{ method, path string }{
		{"POST", "/products"},
		{"PUT", "/products/1"},
	} {
		for _, tc := range []struct{ body, message string }{
			{`{"name":"Keyboard","price":0.001,"quantity":0}`, "price must be a number between 0.01 and 9999999999.99"},
			{`{"name":"Keyboard","price":1.234,"quantity":0}`, "price must be a multiple of 0.01"},
			{`{"name":"Keyboard","price":10000000000,"quantity":0}`, "price must be a number between 0.01 and 9999999999.99"},
			{`{"name":"Keyboard","price":1,"quantity":2147483648}`, "quantity must be between 0 and 2147483647"},
			{`{"name":"` + strings.Repeat("界", 256) + `","price":1,"quantity":0}`, "name must contain 3 to 255 characters"},
		} {
			response := request(t, service, endpoint.method, endpoint.path, tc.body)
			if response.Code != http.StatusBadRequest {
				t.Fatalf("%s: status = %d, body = %s", endpoint.method, response.Code, response.Body.String())
			}
			assertMessage(t, response, tc.message)
		}
	}
}

func TestDeleteReturnsAssignmentMessage(t *testing.T) {
	response := request(t, &fakeService{}, http.MethodDelete, "/products/1", "")
	if response.Code != http.StatusOK || !strings.Contains(response.Body.String(), "product deleted successfully") {
		t.Fatalf("status = %d, body = %s", response.Code, response.Body.String())
	}
}
