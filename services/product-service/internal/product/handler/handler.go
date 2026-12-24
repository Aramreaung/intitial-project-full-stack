package handler

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/COPXD/product-service/internal/product/domain"
	"github.com/COPXD/product-service/internal/product/usecase"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type ProductHandler struct {
	usecase usecase.ProductUsecase
}

const (
	defaultProductPageSize = 10
	maxProductPageSize     = 100
)

func NewProductHandler(productUsecase usecase.ProductUsecase) *ProductHandler {
	return &ProductHandler{
		usecase: productUsecase,
	}
}

// Create Product
func (h *ProductHandler) Create(c *gin.Context) {
	var product domain.Product

	if err := c.ShouldBindJSON(&product); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.usecase.Create(&product); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, product)
}

// Get All Products
func (h *ProductHandler) FindAll(c *gin.Context) {
	page, limit, err := parseProductPagination(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	products, total, err := h.usecase.FindAll(page, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	totalPages := int64(0)
	if total > 0 {
		totalPages = (total-1)/int64(limit) + 1
	}

	c.JSON(http.StatusOK, gin.H{
		"data":        products,
		"page":        page,
		"limit":       limit,
		"total":       total,
		"total_pages": totalPages,
	})
}

// Get All Products - Keyset Pagination
func (h *ProductHandler) FindAllCursor(c *gin.Context) {
	limit := defaultProductPageSize

	// Parse limit
	if rawLimit, exists := c.GetQuery("limit"); exists {
		parsedLimit, err := strconv.Atoi(rawLimit)
		if err != nil || parsedLimit < 1 {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "limit must be a positive integer",
			})
			return
		}

		if parsedLimit > maxProductPageSize {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "limit must not exceed 100",
			})
			return
		}

		limit = parsedLimit
	}

	// Parse after_id
	var afterID uint

	if rawAfterID, exists := c.GetQuery("after_id"); exists {
		parsedID, err := strconv.ParseUint(rawAfterID, 10, strconv.IntSize)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "after_id must be a non-negative integer",
			})
			return
		}

		afterID = uint(parsedID)
	}

	// Fetch limit + 1 records to determine has_more
	products, err := h.usecase.FindAllAfterID(afterID, limit+1)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	hasMore := len(products) > limit

	if hasMore {
		products = products[:limit]
	}

	// Determine next cursor
	var nextCursor *uint

	if len(products) > 0 {
		cursor := products[len(products)-1].ID
		nextCursor = &cursor
	}

	c.JSON(http.StatusOK, gin.H{
		"data":        products,
		"limit":       limit,
		"next_cursor": nextCursor,
		"has_more":    hasMore,
	})
}

func parseProductPagination(c *gin.Context) (int, int, error) {
	page := 1
	if rawPage, exists := c.GetQuery("page"); exists {
		parsedPage, err := strconv.Atoi(rawPage)
		if err != nil || parsedPage < 1 {
			return 0, 0, errors.New("page must be a positive integer")
		}
		page = parsedPage
	}

	limit := defaultProductPageSize
	if rawLimit, exists := c.GetQuery("limit"); exists {
		parsedLimit, err := strconv.Atoi(rawLimit)
		if err != nil || parsedLimit < 1 {
			return 0, 0, errors.New("limit must be a positive integer")
		}
		if parsedLimit > maxProductPageSize {
			return 0, 0, errors.New("limit must not exceed 100")
		}
		limit = parsedLimit
	}

	maxInt := int(^uint(0) >> 1)
	if page-1 > maxInt/limit {
		return 0, 0, errors.New("page is too large")
	}

	return page, limit, nil
}

// Get Product By ID
func (h *ProductHandler) FindByID(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid product ID"})
		return
	}

	product, err := h.usecase.FindByID(uint(id))
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "Product not found"})
			return
		}

		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, product)
}

// Update Product
func (h *ProductHandler) Update(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid product ID"})
		return
	}

	var product domain.Product
	if err := c.ShouldBindJSON(&product); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.usecase.Update(uint(id), &product); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "Product not found"})
			return
		}

		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Product updated successfully"})
}

// Delete Product
func (h *ProductHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid product ID"})
		return
	}

	if err := h.usecase.Delete(uint(id)); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "Product not found"})
			return
		}

		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Product deleted successfully"})
}

var _ = http.StatusOK
