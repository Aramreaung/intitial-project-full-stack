package handler

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	models "github.com/COPXD/product-service/internal/product/domain"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

// Mock Product Usecase
type MockProductUsecase struct {
	mock.Mock
}

func (m *MockProductUsecase) Create(product *models.Product) error {
	args := m.Called(product)
	return args.Error(0)
}

func (m *MockProductUsecase) FindAll(page, limit int) ([]models.Product, int64, error) {
	args := m.Called(page, limit)
	if products := args.Get(0); products != nil {
		return products.([]models.Product), args.Get(1).(int64), args.Error(2)
	}
	return nil, args.Get(1).(int64), args.Error(2)
}

func (m *MockProductUsecase) FindAllAfterID(afterID uint, limit int) ([]models.Product, error) {
	args := m.Called(afterID, limit)

	if products := args.Get(0); products != nil {
		return products.([]models.Product), args.Error(1)
	}

	return nil, args.Error(1)
}

func (m *MockProductUsecase) FindByID(id uint) (*models.Product, error) {
	args := m.Called(id)
	if product := args.Get(0); product != nil {
		return product.(*models.Product), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockProductUsecase) Update(id uint, product *models.Product) error {
	args := m.Called(id, product)
	return args.Error(0)
}

func (m *MockProductUsecase) Delete(id uint) error {
	args := m.Called(id)
	return args.Error(0)
}

func setupTestRouter(handler *ProductHandler) *gin.Engine {
	gin.SetMode(gin.TestMode)

	router := gin.New()

	router.POST("/products", handler.Create)
	router.GET("/products", handler.FindAll)
	router.GET("/products/cursor", handler.FindAllCursor)
	router.GET("/products/:id", handler.FindByID)
	router.PUT("/products/:id", handler.Update)
	router.DELETE("/products/:id", handler.Delete)

	return router
}

// Test Create
func TestProductHandler_Create(t *testing.T) {
	mockUsecase := new(MockProductUsecase)
	handler := NewProductHandler(mockUsecase)
	router := setupTestRouter(handler)

	product := models.Product{
		Name:  "Coffee",
		Price: 150,
		Stock: 10,
	}

	mockUsecase.On("Create", mock.AnythingOfType("*domain.Product")).
		Return(nil)

	body, _ := json.Marshal(product)

	req := httptest.NewRequest(
		http.MethodPost,
		"/products",
		bytes.NewBuffer(body),
	)
	req.Header.Set("Content-Type", "application/json")

	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, req)

	assert.Equal(t, http.StatusCreated, recorder.Code)
	mockUsecase.AssertExpectations(t)
}

func TestProductHandler_FindAllDefaultPagination(t *testing.T) {
	mockUsecase := new(MockProductUsecase)
	handler := NewProductHandler(mockUsecase)
	router := setupTestRouter(handler)

	products := []models.Product{
		{ID: 1, Name: "Coffee", Price: 150},
		{ID: 2, Name: "Latte", Price: 120},
	}

	mockUsecase.On("FindAll", 1, 10).Return(products, int64(2), nil).Once()

	req := httptest.NewRequest(http.MethodGet, "/products", nil)
	recorder := httptest.NewRecorder()

	router.ServeHTTP(recorder, req)

	assert.Equal(t, http.StatusOK, recorder.Code)

	var result struct {
		Data       []models.Product `json:"data"`
		Page       int              `json:"page"`
		Limit      int              `json:"limit"`
		Total      int64            `json:"total"`
		TotalPages int64            `json:"total_pages"`
	}
	err := json.Unmarshal(recorder.Body.Bytes(), &result)

	assert.NoError(t, err)
	assert.Len(t, result.Data, 2)
	assert.Equal(t, 1, result.Page)
	assert.Equal(t, 10, result.Limit)
	assert.Equal(t, int64(2), result.Total)
	assert.Equal(t, int64(1), result.TotalPages)

	mockUsecase.AssertExpectations(t)
}

func TestProductHandler_FindAllCustomPagination(t *testing.T) {
	mockUsecase := new(MockProductUsecase)
	router := setupTestRouter(NewProductHandler(mockUsecase))
	products := []models.Product{{ID: 2, Name: "Latte"}}
	mockUsecase.On("FindAll", 2, 1).Return(products, int64(3), nil).Once()
	recorder := httptest.NewRecorder()

	router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/products?page=2&limit=1", nil))

	assert.Equal(t, http.StatusOK, recorder.Code)
	assert.JSONEq(t, `{"data":[{"id":2,"created_at":"0001-01-01T00:00:00Z","updated_at":"0001-01-01T00:00:00Z","name":"Latte","description":"","price":0,"stock":0}],"page":2,"limit":1,"total":3,"total_pages":3}`, recorder.Body.String())
	mockUsecase.AssertExpectations(t)
}

func TestProductHandler_FindAllInvalidPagination(t *testing.T) {
	for _, path := range []string{
		"/products?page=0",
		"/products?page=invalid",
		"/products?limit=invalid",
		"/products?limit=0",
		"/products?limit=101",
	} {
		t.Run(path, func(t *testing.T) {
			mockUsecase := new(MockProductUsecase)
			router := setupTestRouter(NewProductHandler(mockUsecase))
			recorder := httptest.NewRecorder()

			router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, path, nil))

			assert.Equal(t, http.StatusBadRequest, recorder.Code)
			assert.JSONEq(t, `{"error":"Invalid pagination parameters","code":"INVALID_REQUEST"}`, recorder.Body.String())
			mockUsecase.AssertNotCalled(t, "FindAll", mock.Anything, mock.Anything)
		})
	}
}

func TestFindAllCursor_Success(t *testing.T) {
	mockUsecase := new(MockProductUsecase)
	router := setupTestRouter(NewProductHandler(mockUsecase))
	products := []models.Product{
		{ID: 1, Name: "Coffee"},
		{ID: 2, Name: "Latte"},
		{ID: 3, Name: "Tea"},
	}
	mockUsecase.On("FindAllAfterID", uint(0), 3).Return(products, nil).Once()
	recorder := httptest.NewRecorder()

	router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/products/cursor?limit=2", nil))

	assert.Equal(t, http.StatusOK, recorder.Code)
	var result struct {
		Data       []models.Product `json:"data"`
		Limit      int              `json:"limit"`
		NextCursor *uint            `json:"next_cursor"`
		HasMore    bool             `json:"has_more"`
	}
	require.NoError(t, json.Unmarshal(recorder.Body.Bytes(), &result))
	require.Len(t, result.Data, 2)
	require.NotNil(t, result.NextCursor)
	assert.Equal(t, []uint{1, 2}, []uint{result.Data[0].ID, result.Data[1].ID})
	assert.Equal(t, 2, result.Limit)
	assert.Equal(t, uint(2), *result.NextCursor)
	assert.True(t, result.HasMore)
	mockUsecase.AssertExpectations(t)
}

func TestFindAllCursor_NextPage(t *testing.T) {
	mockUsecase := new(MockProductUsecase)
	router := setupTestRouter(NewProductHandler(mockUsecase))
	products := []models.Product{
		{ID: 11, Name: "Product 11"},
		{ID: 12, Name: "Product 12"},
		{ID: 13, Name: "Product 13"},
	}
	mockUsecase.On("FindAllAfterID", uint(10), 3).Return(products, nil).Once()
	recorder := httptest.NewRecorder()

	router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/products/cursor?limit=2&after_id=10", nil))

	assert.Equal(t, http.StatusOK, recorder.Code)
	var result struct {
		Data       []models.Product `json:"data"`
		NextCursor *uint            `json:"next_cursor"`
		HasMore    bool             `json:"has_more"`
	}
	require.NoError(t, json.Unmarshal(recorder.Body.Bytes(), &result))
	require.Len(t, result.Data, 2)
	require.NotNil(t, result.NextCursor)
	assert.Equal(t, []uint{11, 12}, []uint{result.Data[0].ID, result.Data[1].ID})
	assert.Equal(t, uint(12), *result.NextCursor)
	assert.True(t, result.HasMore)
	mockUsecase.AssertExpectations(t)
}

func TestFindAllCursor_InvalidLimit(t *testing.T) {
	mockUsecase := new(MockProductUsecase)
	router := setupTestRouter(NewProductHandler(mockUsecase))
	recorder := httptest.NewRecorder()

	router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/products/cursor?limit=invalid", nil))

	assert.Equal(t, http.StatusBadRequest, recorder.Code)
	assert.JSONEq(t, `{"error":"Invalid pagination parameters","code":"INVALID_REQUEST"}`, recorder.Body.String())
	mockUsecase.AssertNotCalled(t, "FindAllAfterID", mock.Anything, mock.Anything)
}

func TestFindAllCursor_LimitExceedsMaximum(t *testing.T) {
	mockUsecase := new(MockProductUsecase)
	router := setupTestRouter(NewProductHandler(mockUsecase))
	recorder := httptest.NewRecorder()

	router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/products/cursor?limit=101", nil))

	assert.Equal(t, http.StatusBadRequest, recorder.Code)
	assert.JSONEq(t, `{"error":"Invalid pagination parameters","code":"INVALID_REQUEST"}`, recorder.Body.String())
	mockUsecase.AssertNotCalled(t, "FindAllAfterID", mock.Anything, mock.Anything)
}

func TestFindAllCursor_InvalidAfterID(t *testing.T) {
	mockUsecase := new(MockProductUsecase)
	router := setupTestRouter(NewProductHandler(mockUsecase))
	recorder := httptest.NewRecorder()

	router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/products/cursor?after_id=invalid", nil))

	assert.Equal(t, http.StatusBadRequest, recorder.Code)
	assert.JSONEq(t, `{"error":"Invalid pagination parameters","code":"INVALID_REQUEST"}`, recorder.Body.String())
	mockUsecase.AssertNotCalled(t, "FindAllAfterID", mock.Anything, mock.Anything)
}

func TestFindAllCursor_LastPage(t *testing.T) {
	mockUsecase := new(MockProductUsecase)
	router := setupTestRouter(NewProductHandler(mockUsecase))
	products := []models.Product{{ID: 42, Name: "Final product"}}
	mockUsecase.On("FindAllAfterID", uint(41), 3).Return(products, nil).Once()
	recorder := httptest.NewRecorder()

	router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/products/cursor?limit=2&after_id=41", nil))

	assert.Equal(t, http.StatusOK, recorder.Code)
	var result struct {
		Data       []models.Product `json:"data"`
		NextCursor *uint            `json:"next_cursor"`
		HasMore    bool             `json:"has_more"`
	}
	require.NoError(t, json.Unmarshal(recorder.Body.Bytes(), &result))
	require.Len(t, result.Data, 1)
	require.NotNil(t, result.NextCursor)
	assert.Equal(t, uint(42), *result.NextCursor)
	assert.False(t, result.HasMore)
	mockUsecase.AssertExpectations(t)
}

func TestFindAllCursor_UsecaseError(t *testing.T) {
	mockUsecase := new(MockProductUsecase)
	router := setupTestRouter(NewProductHandler(mockUsecase))
	mockUsecase.On("FindAllAfterID", uint(10), 11).
		Return([]models.Product(nil), errors.New("query failed")).Once()
	recorder := httptest.NewRecorder()

	router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/products/cursor?after_id=10", nil))

	assert.Equal(t, http.StatusInternalServerError, recorder.Code)
	assert.JSONEq(t, `{"error":"An unexpected error occurred","code":"INTERNAL_SERVER_ERROR"}`, recorder.Body.String())
	assert.NotContains(t, recorder.Body.String(), "query failed")
	mockUsecase.AssertExpectations(t)
}

// Test FindByID
func TestProductHandler_FindByID(t *testing.T) {
	mockUsecase := new(MockProductUsecase)
	handler := NewProductHandler(mockUsecase)
	router := setupTestRouter(handler)

	product := &models.Product{
		ID:   1,
		Name: "Coffee",
	}

	mockUsecase.On("FindByID", uint(1)).Return(product, nil)

	req := httptest.NewRequest(http.MethodGet, "/products/1", nil)
	recorder := httptest.NewRecorder()

	router.ServeHTTP(recorder, req)

	assert.Equal(t, http.StatusOK, recorder.Code)
	mockUsecase.AssertExpectations(t)
}

// Test Update
func TestProductHandler_Update(t *testing.T) {
	mockUsecase := new(MockProductUsecase)
	handler := NewProductHandler(mockUsecase)
	router := setupTestRouter(handler)

	product := models.Product{
		Name:  "Latte",
		Price: 120,
		Stock: 5,
	}

	mockUsecase.On("Update", uint(1), mock.AnythingOfType("*domain.Product")).
		Return(nil)

	body, _ := json.Marshal(product)

	req := httptest.NewRequest(
		http.MethodPut,
		"/products/1",
		bytes.NewBuffer(body),
	)
	req.Header.Set("Content-Type", "application/json")

	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, req)

	assert.Equal(t, http.StatusOK, recorder.Code)
	mockUsecase.AssertExpectations(t)
}

// Test Delete
func TestProductHandler_Delete(t *testing.T) {
	mockUsecase := new(MockProductUsecase)
	handler := NewProductHandler(mockUsecase)
	router := setupTestRouter(handler)

	mockUsecase.On("Delete", uint(1)).Return(nil)

	req := httptest.NewRequest(http.MethodDelete, "/products/1", nil)
	recorder := httptest.NewRecorder()

	router.ServeHTTP(recorder, req)

	assert.Equal(t, http.StatusOK, recorder.Code)
	mockUsecase.AssertExpectations(t)
}

// Test FindByID Not Found
func TestProductHandler_FindByIDNotFound(t *testing.T) {
	mockUsecase := new(MockProductUsecase)
	handler := NewProductHandler(mockUsecase)
	router := setupTestRouter(handler)

	mockUsecase.On("FindByID", uint(999)).
		Return(nil, gorm.ErrRecordNotFound)

	req := httptest.NewRequest(http.MethodGet, "/products/999", nil)
	recorder := httptest.NewRecorder()

	router.ServeHTTP(recorder, req)

	assert.Equal(t, http.StatusNotFound, recorder.Code)
	mockUsecase.AssertExpectations(t)
}

func TestProductHandler_CreateInvalidJSON(t *testing.T) {
	mockUsecase := new(MockProductUsecase)
	router := setupTestRouter(NewProductHandler(mockUsecase))
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodPost, "/products", bytes.NewBufferString("{"))
	request.Header.Set("Content-Type", "application/json")

	router.ServeHTTP(recorder, request)

	assert.Equal(t, http.StatusBadRequest, recorder.Code)
	assert.JSONEq(t, `{"error":"Invalid request body","code":"INVALID_REQUEST"}`, recorder.Body.String())
	mockUsecase.AssertNotCalled(t, "Create", mock.Anything)
}

func TestProductHandler_CreateUsecaseError(t *testing.T) {
	mockUsecase := new(MockProductUsecase)
	router := setupTestRouter(NewProductHandler(mockUsecase))
	mockUsecase.On("Create", mock.AnythingOfType("*domain.Product")).
		Return(errors.New("create failed")).Once()
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodPost, "/products", bytes.NewBufferString(`{"name":"Coffee","price":150}`))
	request.Header.Set("Content-Type", "application/json")

	router.ServeHTTP(recorder, request)

	assert.Equal(t, http.StatusInternalServerError, recorder.Code)
	assert.JSONEq(t, `{"error":"An unexpected error occurred","code":"INTERNAL_SERVER_ERROR"}`, recorder.Body.String())
	assert.NotContains(t, recorder.Body.String(), "create failed")
	mockUsecase.AssertExpectations(t)
}

func TestProductHandler_FindAllUsecaseError(t *testing.T) {
	mockUsecase := new(MockProductUsecase)
	router := setupTestRouter(NewProductHandler(mockUsecase))
	mockUsecase.On("FindAll", 1, 10).Return([]models.Product(nil), int64(0), errors.New("query failed")).Once()
	recorder := httptest.NewRecorder()

	router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/products", nil))

	assert.Equal(t, http.StatusInternalServerError, recorder.Code)
	assert.JSONEq(t, `{"error":"An unexpected error occurred","code":"INTERNAL_SERVER_ERROR"}`, recorder.Body.String())
	assert.NotContains(t, recorder.Body.String(), "query failed")
	mockUsecase.AssertExpectations(t)
}

func TestProductHandler_FindByIDInvalidID(t *testing.T) {
	mockUsecase := new(MockProductUsecase)
	router := setupTestRouter(NewProductHandler(mockUsecase))
	recorder := httptest.NewRecorder()

	router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/products/abc", nil))

	assert.Equal(t, http.StatusBadRequest, recorder.Code)
	assert.JSONEq(t, `{"error":"Invalid product ID","code":"INVALID_REQUEST"}`, recorder.Body.String())
	mockUsecase.AssertNotCalled(t, "FindByID", mock.Anything)
}

func TestProductHandler_FindByIDUsecaseError(t *testing.T) {
	mockUsecase := new(MockProductUsecase)
	router := setupTestRouter(NewProductHandler(mockUsecase))
	mockUsecase.On("FindByID", uint(7)).Return((*models.Product)(nil), errors.New("query failed")).Once()
	recorder := httptest.NewRecorder()

	router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/products/7", nil))

	assert.Equal(t, http.StatusInternalServerError, recorder.Code)
	assert.JSONEq(t, `{"error":"An unexpected error occurred","code":"INTERNAL_SERVER_ERROR"}`, recorder.Body.String())
	assert.NotContains(t, recorder.Body.String(), "query failed")
	mockUsecase.AssertExpectations(t)
}

func TestProductHandler_UpdateInvalidID(t *testing.T) {
	mockUsecase := new(MockProductUsecase)
	router := setupTestRouter(NewProductHandler(mockUsecase))
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodPut, "/products/abc", bytes.NewBufferString(`{"name":"Latte"}`))
	request.Header.Set("Content-Type", "application/json")

	router.ServeHTTP(recorder, request)

	assert.Equal(t, http.StatusBadRequest, recorder.Code)
	assert.JSONEq(t, `{"error":"Invalid product ID","code":"INVALID_REQUEST"}`, recorder.Body.String())
	mockUsecase.AssertNotCalled(t, "Update", mock.Anything, mock.Anything)
}

func TestProductHandler_UpdateInvalidJSON(t *testing.T) {
	mockUsecase := new(MockProductUsecase)
	router := setupTestRouter(NewProductHandler(mockUsecase))
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodPut, "/products/7", bytes.NewBufferString("{"))
	request.Header.Set("Content-Type", "application/json")

	router.ServeHTTP(recorder, request)

	assert.Equal(t, http.StatusBadRequest, recorder.Code)
	assert.JSONEq(t, `{"error":"Invalid request body","code":"INVALID_REQUEST"}`, recorder.Body.String())
	mockUsecase.AssertNotCalled(t, "Update", mock.Anything, mock.Anything)
}

func TestProductHandler_UpdateNotFound(t *testing.T) {
	mockUsecase := new(MockProductUsecase)
	router := setupTestRouter(NewProductHandler(mockUsecase))
	mockUsecase.On("Update", uint(7), mock.AnythingOfType("*domain.Product")).
		Return(gorm.ErrRecordNotFound).Once()
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodPut, "/products/7", bytes.NewBufferString(`{"name":"Latte"}`))
	request.Header.Set("Content-Type", "application/json")

	router.ServeHTTP(recorder, request)

	assert.Equal(t, http.StatusNotFound, recorder.Code)
	assert.JSONEq(t, `{"error":"Product not found","code":"PRODUCT_NOT_FOUND"}`, recorder.Body.String())
	mockUsecase.AssertExpectations(t)
}

func TestProductHandler_UpdateUsecaseError(t *testing.T) {
	mockUsecase := new(MockProductUsecase)
	router := setupTestRouter(NewProductHandler(mockUsecase))
	mockUsecase.On("Update", uint(7), mock.AnythingOfType("*domain.Product")).
		Return(errors.New("update failed")).Once()
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodPut, "/products/7", bytes.NewBufferString(`{"name":"Latte"}`))
	request.Header.Set("Content-Type", "application/json")

	router.ServeHTTP(recorder, request)

	assert.Equal(t, http.StatusInternalServerError, recorder.Code)
	assert.JSONEq(t, `{"error":"An unexpected error occurred","code":"INTERNAL_SERVER_ERROR"}`, recorder.Body.String())
	assert.NotContains(t, recorder.Body.String(), "update failed")
	mockUsecase.AssertExpectations(t)
}

func TestProductHandler_DeleteInvalidID(t *testing.T) {
	mockUsecase := new(MockProductUsecase)
	router := setupTestRouter(NewProductHandler(mockUsecase))
	recorder := httptest.NewRecorder()

	router.ServeHTTP(recorder, httptest.NewRequest(http.MethodDelete, "/products/abc", nil))

	assert.Equal(t, http.StatusBadRequest, recorder.Code)
	assert.JSONEq(t, `{"error":"Invalid product ID","code":"INVALID_REQUEST"}`, recorder.Body.String())
	mockUsecase.AssertNotCalled(t, "Delete", mock.Anything)
}

func TestProductHandler_DeleteNotFound(t *testing.T) {
	mockUsecase := new(MockProductUsecase)
	router := setupTestRouter(NewProductHandler(mockUsecase))
	mockUsecase.On("Delete", uint(7)).Return(gorm.ErrRecordNotFound).Once()
	recorder := httptest.NewRecorder()

	router.ServeHTTP(recorder, httptest.NewRequest(http.MethodDelete, "/products/7", nil))

	assert.Equal(t, http.StatusNotFound, recorder.Code)
	assert.JSONEq(t, `{"error":"Product not found","code":"PRODUCT_NOT_FOUND"}`, recorder.Body.String())
	mockUsecase.AssertExpectations(t)
}

func TestProductHandler_DeleteUsecaseError(t *testing.T) {
	mockUsecase := new(MockProductUsecase)
	router := setupTestRouter(NewProductHandler(mockUsecase))
	mockUsecase.On("Delete", uint(7)).Return(errors.New("delete failed")).Once()
	recorder := httptest.NewRecorder()

	router.ServeHTTP(recorder, httptest.NewRequest(http.MethodDelete, "/products/7", nil))

	assert.Equal(t, http.StatusInternalServerError, recorder.Code)
	assert.JSONEq(t, `{"error":"An unexpected error occurred","code":"INTERNAL_SERVER_ERROR"}`, recorder.Body.String())
	assert.NotContains(t, recorder.Body.String(), "delete failed")
	mockUsecase.AssertExpectations(t)
}
