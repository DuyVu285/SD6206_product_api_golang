package routes

import (
	"net/http"

	"github.com/DuyVu285/SD6206_product_api_golang/internal/handlers"
	"github.com/gin-gonic/gin"
)

func New(productHandler *handlers.ProductHandler) *gin.Engine {
	router := gin.New()
	router.Use(gin.Logger(), gin.Recovery())

	router.GET("/healthz", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})
	router.POST("/products", productHandler.Create)
	router.GET("/products", productHandler.List)
	router.GET("/products/:id", productHandler.GetByID)
	router.PUT("/products/:id", productHandler.Update)
	router.DELETE("/products/:id", productHandler.Delete)

	return router
}
