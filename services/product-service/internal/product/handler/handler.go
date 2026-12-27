package handler

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/COPXD/product-service/internal/product/domain"
	"github.com/COPXD/product-service/internal/product/usecase"
	"github.com/COPXD/product-service/internal/shared/apierror"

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
		apierror.Write(c, http.StatusBadRequest, "INVALID_REQUEST", "Invalid request body")
		return
	}

	if err := h.usecase.Create(&product); err != nil {
		apierror.Internal(c, "product.create", err)
		return
	}

	c.JSON(http.StatusCreated, product)
}

// Get All Products
func (h *ProductHandler) FindAll(c *gin.Context) {
	page, limit, err := parseProductPagination(c)
	if err != nil {
		apierror.Write(c, http.StatusBadRequest, "INVALID_REQUEST", "Invalid pagination parameters")
		return
	}

	products, total, err := h.usecase.FindAll(page, limit)
	if err != nil {
		apierror.Internal(c, "product.find_all", err)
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
			apierror.Write(c, http.StatusBadRequest, "INVALID_REQUEST", "Invalid pagination parameters")
			return
		}

		if parsedLimit > maxProductPageSize {
			apierror.Write(c, http.StatusBadRequest, "INVALID_REQUEST", "Invalid pagination parameters")
			return
		}

		limit = parsedLimit
	}

	// Parse after_id
	var afterID uint

	if rawAfterID, exists := c.GetQuery("after_id"); exists {
		parsedID, err := strconv.ParseUint(rawAfterID, 10, strconv.IntSize)
		if err != nil {
			apierror.Write(c, http.StatusBadRequest, "INVALID_REQUEST", "Invalid pagination parameters")
			return
		}

		afterID = uint(parsedID)
	}

	// Fetch limit + 1 records to determine has_more
	products, err := h.usecase.FindAllAfterID(afterID, limit+1)
	if err != nil {
		apierror.Internal(c, "product.find_all_cursor", err)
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
		apierror.Write(c, http.StatusBadRequest, "INVALID_REQUEST", "Invalid product ID")
		return
	}

	product, err := h.usecase.FindByID(uint(id))
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			apierror.Write(c, http.StatusNotFound, "PRODUCT_NOT_FOUND", "Product not found")
			return
		}

		apierror.Internal(c, "product.find_by_id", err)
		return
	}

	c.JSON(http.StatusOK, product)
}

// Update Product
func (h *ProductHandler) Update(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		apierror.Write(c, http.StatusBadRequest, "INVALID_REQUEST", "Invalid product ID")
		return
	}

	var product domain.Product
	if err := c.ShouldBindJSON(&product); err != nil {
		apierror.Write(c, http.StatusBadRequest, "INVALID_REQUEST", "Invalid request body")
		return
	}

	if err := h.usecase.Update(uint(id), &product); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			apierror.Write(c, http.StatusNotFound, "PRODUCT_NOT_FOUND", "Product not found")
			return
		}

		apierror.Internal(c, "product.update", err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Product updated successfully"})
}

// Delete Product
func (h *ProductHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		apierror.Write(c, http.StatusBadRequest, "INVALID_REQUEST", "Invalid product ID")
		return
	}

	if err := h.usecase.Delete(uint(id)); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			apierror.Write(c, http.StatusNotFound, "PRODUCT_NOT_FOUND", "Product not found")
			return
		}

		apierror.Internal(c, "product.delete", err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Product deleted successfully"})
}

var _ = http.StatusOK
