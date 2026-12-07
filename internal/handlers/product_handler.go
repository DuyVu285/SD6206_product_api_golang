package handlers

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/example/product-api/internal/models"
	"github.com/example/product-api/internal/repositories"
	"github.com/example/product-api/internal/services"
	"github.com/gin-gonic/gin"
)

type ProductHandler struct {
	service services.ProductService
}

func NewProductHandler(service services.ProductService) *ProductHandler {
	return &ProductHandler{service: service}
}

func message(c *gin.Context, status int, text string) {
	c.JSON(status, gin.H{"message": text})
}

func parseID(c *gin.Context) (int64, bool) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		message(c, http.StatusBadRequest, "id must be a positive integer")
		return 0, false
	}
	return id, true
}

func decodeInput(c *gin.Context) (models.ProductInput, error) {
	var input models.ProductInput
	decoder := json.NewDecoder(c.Request.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&input); err != nil {
		return input, err
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return input, errors.New("request body must contain one JSON object")
	}
	return input, nil
}

func writeServiceError(c *gin.Context, err error) {
	if errors.Is(err, repositories.ErrProductNotFound) {
		message(c, http.StatusNotFound, err.Error())
		return
	}
	message(c, http.StatusInternalServerError, "internal server error")
}

func validationMessage(err error) string {
	return strings.TrimPrefix(err.Error(), services.ErrValidation.Error()+": ")
}

func (h *ProductHandler) Create(c *gin.Context) {
	input, err := decodeInput(c)
	if err != nil {
		message(c, http.StatusBadRequest, "invalid JSON body: "+err.Error())
		return
	}
	product, err := h.service.Create(c.Request.Context(), input)
	if err != nil {
		if errors.Is(err, services.ErrValidation) {
			message(c, http.StatusBadRequest, validationMessage(err))
			return
		}
		writeServiceError(c, err)
		return
	}
	c.JSON(http.StatusCreated, product)
}

func (h *ProductHandler) List(c *gin.Context) {
	products, err := h.service.List(c.Request.Context(), c.Query("keyword"))
	if err != nil {
		writeServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, products)
}

func (h *ProductHandler) GetByID(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	product, err := h.service.GetByID(c.Request.Context(), id)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, product)
}

func (h *ProductHandler) Update(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	input, err := decodeInput(c)
	if err != nil {
		message(c, http.StatusBadRequest, "invalid JSON body: "+err.Error())
		return
	}
	product, err := h.service.Update(c.Request.Context(), id, input)
	if err != nil {
		if errors.Is(err, repositories.ErrProductNotFound) {
			writeServiceError(c, err)
			return
		}
		if errors.Is(err, services.ErrValidation) {
			message(c, http.StatusBadRequest, validationMessage(err))
			return
		}
		writeServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, product)
}

func (h *ProductHandler) Delete(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	if err := h.service.Delete(c.Request.Context(), id); err != nil {
		writeServiceError(c, err)
		return
	}
	message(c, http.StatusOK, "product deleted successfully")
}
