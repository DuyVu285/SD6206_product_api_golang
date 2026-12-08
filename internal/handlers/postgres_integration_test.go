package handlers_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/DuyVu285/SD6206_product_api_golang/internal/handlers"
	"github.com/DuyVu285/SD6206_product_api_golang/internal/models"
	"github.com/DuyVu285/SD6206_product_api_golang/internal/repositories"
	"github.com/DuyVu285/SD6206_product_api_golang/internal/routes"
	"github.com/DuyVu285/SD6206_product_api_golang/internal/services"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

func TestPostgresCRUD(t *testing.T) {
	databaseURL := os.Getenv("PRODUCT_API_TEST_DATABASE_URL")
	if databaseURL == "" {
		t.Skip("set PRODUCT_API_TEST_DATABASE_URL to a migrated PostgreSQL test database")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()

	repository := repositories.NewPostgresProductRepository(pool)
	service := services.NewProductService(repository)
	gin.SetMode(gin.TestMode)
	router := routes.New(handlers.NewProductHandler(service))
	call := func(method, path, body string, status int) *httptest.ResponseRecorder {
		t.Helper()
		response := serveRequest(router, method, path, body)
		if response.Code != status {
			t.Fatalf("%s %s: got %d, want %d, body = %s", method, path, response.Code, status, response.Body.String())
		}
		return response
	}

	keyword := fmt.Sprintf("CRUD-%d", time.Now().UnixNano())
	create := fmt.Sprintf(`{"name":"Keyboard","description":%q,"price":9999999999.99,"quantity":0}`, keyword)
	var created models.Product
	decodeResponse(t, call("POST", "/products", create, 201), &created)
	deleted := false
	defer func() {
		if !deleted {
			cleanupCtx, cleanupCancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cleanupCancel()
			if err := repository.Delete(cleanupCtx, created.ID); err != nil {
				t.Errorf("clean up product %d: %v", created.ID, err)
			}
		}
	}()
	if created.ID <= 0 || created.Price != "9999999999.99" || created.Quantity != 0 ||
		created.CreatedAt.IsZero() || !created.CreatedAt.Equal(created.UpdatedAt) {
		t.Fatalf("unexpected created product: %+v", created)
	}

	path := fmt.Sprintf("/products/%d", created.ID)
	var fetched models.Product
	decodeResponse(t, call("GET", path, "", 200), &fetched)
	if fetched != created {
		t.Fatalf("fetched product = %+v, want %+v", fetched, created)
	}
	var matches []models.Product
	decodeResponse(t, call("GET", "/products?keyword="+strings.ToLower(keyword), "", 200), &matches)
	if len(matches) != 1 || matches[0] != created {
		t.Fatalf("unexpected search results: %+v", matches)
	}

	var updated models.Product
	decodeResponse(t, call("PUT", path, `{"name":"Updated keyboard","price":1e-2,"quantity":2147483647}`, 200), &updated)
	if updated.ID != created.ID || updated.Price != "0.01" || updated.Quantity != 2147483647 ||
		updated.Name != "Updated keyboard" || updated.Description != "" ||
		!updated.CreatedAt.Equal(created.CreatedAt) || !updated.UpdatedAt.After(created.UpdatedAt) {
		t.Fatalf("unexpected updated product: %+v", updated)
	}
	assertMessage(t, call("DELETE", path, "", 200), "product deleted successfully")
	deleted = true
	assertMessage(t, call("GET", path, "", 404), "product not found")
}

func decodeResponse(t *testing.T, response *httptest.ResponseRecorder, target any) {
	t.Helper()
	if err := json.Unmarshal(response.Body.Bytes(), target); err != nil {
		t.Fatalf("decode %s: %v", response.Body.String(), err)
	}
}
