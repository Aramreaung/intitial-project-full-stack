package usecase

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/COPXD/product-service/infrastructure/cache/store"
	productcache "github.com/COPXD/product-service/internal/product/cache"
	models "github.com/COPXD/product-service/internal/product/domain"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// Mock Repository
type MockProductRepository struct {
	mock.Mock
}

func (m *MockProductRepository) Create(product *models.Product) error {
	args := m.Called(product)
	return args.Error(0)
}

func (m *MockProductRepository) FindAll(page, limit int) ([]models.Product, int64, error) {
	args := m.Called(page, limit)
	if products := args.Get(0); products != nil {
		return products.([]models.Product), args.Get(1).(int64), args.Error(2)
	}
	return nil, args.Get(1).(int64), args.Error(2)
}

func (m *MockProductRepository) FindByID(id uint) (*models.Product, error) {
	args := m.Called(id)
	if product := args.Get(0); product != nil {
		return product.(*models.Product), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockProductRepository) Update(product *models.Product) error {
	args := m.Called(product)
	return args.Error(0)
}

func (m *MockProductRepository) Delete(id uint) error {
	args := m.Called(id)
	return args.Error(0)
}

func (m *MockProductRepository) FindAllAfterID(
	afterID uint,
	limit int,
) ([]models.Product, error) {
	args := m.Called(afterID, limit)

	if products, ok := args.Get(0).([]models.Product); ok {
		return products, args.Error(1)
	}

	return nil, args.Error(1)
}

// Mock Cache Store
type MockCacheStore struct {
	mock.Mock
}

func (m *MockCacheStore) Get(ctx context.Context, key string) (string, error) {
	args := m.Called(ctx, key)
	return args.String(0), args.Error(1)
}

func (m *MockCacheStore) Set(
	ctx context.Context,
	key string,
	value string,
	ttl time.Duration,
) error {
	args := m.Called(ctx, key, value, ttl)
	return args.Error(0)
}

func (m *MockCacheStore) Incr(
	ctx context.Context,
	key string,
) (int64, error) {
	args := m.Called(ctx, key)

	var value int64
	if args.Get(0) != nil {
		value = args.Get(0).(int64)
	}

	return value, args.Error(1)
}

func (m *MockCacheStore) Del(ctx context.Context, keys ...string) error {
	args := m.Called(ctx, keys)
	return args.Error(0)
}

func (m *MockCacheStore) DelPattern(ctx context.Context, pattern string) error {
	args := m.Called(ctx, pattern)
	return args.Error(0)
}

var _ store.CacheStore = (*MockCacheStore)(nil)

const testVersionKey = productcache.CursorVersionKey

func testCursorKey(version string, afterID uint, limit int) string {
	return productcache.CursorKey(version, afterID, limit)
}

func testOffsetKey(version string, page, limit int) string {
	return productcache.OffsetKey(version, page, limit)
}

// Test Create
func TestProductUsecase_Create(t *testing.T) {
	repo := new(MockProductRepository)
	usecase := NewProductUsecase(repo)

	product := &models.Product{Name: "Coffee", Price: 150}

	repo.On("Create", product).Return(nil)

	err := usecase.Create(product)

	assert.NoError(t, err)
	repo.AssertExpectations(t)
}

// Test FindAll
func TestProductUsecase_FindAll(t *testing.T) {
	repo := new(MockProductRepository)
	usecase := NewProductUsecase(repo)

	products := []models.Product{
		{ID: 1, Name: "Coffee", Price: 150},
	}

	repo.On("FindAll", 2, 1).Return(products, int64(3), nil)

	result, total, err := usecase.FindAll(2, 1)

	assert.NoError(t, err)
	assert.Len(t, result, 1)
	assert.Equal(t, "Coffee", result[0].Name)
	assert.Equal(t, int64(3), total)
	repo.AssertExpectations(t)
}

// Test FindByID
func TestProductUsecase_FindByID(t *testing.T) {
	repo := new(MockProductRepository)
	usecase := NewProductUsecase(repo)

	product := &models.Product{ID: 1, Name: "Coffee"}

	repo.On("FindByID", uint(1)).Return(product, nil)

	result, err := usecase.FindByID(1)

	assert.NoError(t, err)
	assert.Equal(t, "Coffee", result.Name)
	repo.AssertExpectations(t)
}

// Test Update
func TestProductUsecase_Update(t *testing.T) {
	repo := new(MockProductRepository)
	usecase := NewProductUsecase(repo)

	existing := &models.Product{
		ID:   1,
		Name: "Coffee",
	}

	updated := &models.Product{
		Name:  "Latte",
		Price: 120,
		Stock: 10,
	}

	repo.On("FindByID", uint(1)).Return(existing, nil)
	repo.On("Update", mock.Anything).Return(nil)

	err := usecase.Update(1, updated)

	assert.NoError(t, err)
	assert.Equal(t, "Latte", existing.Name)
	assert.Equal(t, float64(120), existing.Price)
	assert.Equal(t, 10, existing.Stock)
	repo.AssertExpectations(t)
}

// Test Delete
func TestProductUsecase_Delete(t *testing.T) {
	repo := new(MockProductRepository)
	usecase := NewProductUsecase(repo)

	repo.On("Delete", uint(1)).Return(nil)

	err := usecase.Delete(1)

	assert.NoError(t, err)
	repo.AssertExpectations(t)
}

// Test Update Not Found
func TestProductUsecase_UpdateNotFound(t *testing.T) {
	repo := new(MockProductRepository)
	usecase := NewProductUsecase(repo)

	repo.On("FindByID", uint(999)).Return(nil, errors.New("record not found"))

	err := usecase.Update(999, &models.Product{Name: "Test"})

	assert.Error(t, err)
	repo.AssertExpectations(t)
}

func TestProductUsecase_CreateError(t *testing.T) {
	repo := new(MockProductRepository)
	usecase := NewProductUsecase(repo)
	expectedErr := errors.New("create failed")
	product := &models.Product{Name: "Coffee"}

	repo.On("Create", product).Return(expectedErr).Once()

	err := usecase.Create(product)

	assert.ErrorIs(t, err, expectedErr)
	repo.AssertExpectations(t)
}

func TestProductUsecase_FindAllError(t *testing.T) {
	repo := new(MockProductRepository)
	usecase := NewProductUsecase(repo)
	expectedErr := errors.New("query failed")

	repo.On("FindAll", 1, 10).
		Return([]models.Product(nil), int64(0), expectedErr).Once()

	products, total, err := usecase.FindAll(1, 10)

	assert.Nil(t, products)
	assert.Zero(t, total)
	assert.ErrorIs(t, err, expectedErr)
	repo.AssertExpectations(t)
}

func TestProductUsecase_FindByIDError(t *testing.T) {
	repo := new(MockProductRepository)
	usecase := NewProductUsecase(repo)
	expectedErr := errors.New("query failed")

	repo.On("FindByID", uint(7)).
		Return((*models.Product)(nil), expectedErr).Once()

	product, err := usecase.FindByID(7)

	assert.Nil(t, product)
	assert.ErrorIs(t, err, expectedErr)
	repo.AssertExpectations(t)
}

func TestProductUsecase_UpdateRepositoryError(t *testing.T) {
	repo := new(MockProductRepository)
	usecase := NewProductUsecase(repo)
	expectedErr := errors.New("update failed")
	existing := &models.Product{
		ID: 7, Name: "Coffee", Description: "Old", Price: 100, Stock: 2,
	}
	updated := &models.Product{
		Name: "Latte", Description: "New", Price: 150, Stock: 5,
	}

	repo.On("FindByID", uint(7)).Return(existing, nil).Once()
	repo.On("Update", mock.MatchedBy(func(product *models.Product) bool {
		return product == existing &&
			product.Name == updated.Name &&
			product.Description == updated.Description &&
			product.Price == updated.Price &&
			product.Stock == updated.Stock
	})).Return(expectedErr).Once()

	err := usecase.Update(7, updated)

	assert.ErrorIs(t, err, expectedErr)
	repo.AssertExpectations(t)
}

func TestProductUsecase_DeleteError(t *testing.T) {
	repo := new(MockProductRepository)
	usecase := NewProductUsecase(repo)
	expectedErr := errors.New("delete failed")

	repo.On("Delete", uint(7)).Return(expectedErr).Once()

	err := usecase.Delete(7)

	assert.ErrorIs(t, err, expectedErr)
	repo.AssertExpectations(t)
}

// Cache Hit
func TestProductUsecase_FindAllAfterID_CacheHit(t *testing.T) {
	repo := new(MockProductRepository)
	cacheStore := new(MockCacheStore)

	products := []models.Product{
		{ID: 1, Name: "Coffee", Price: 150, Stock: 10},
	}

	cachedData, err := json.Marshal(products)
	assert.NoError(t, err)

	key := testCursorKey("0", 0, 10)

	cacheStore.On("Get", mock.Anything, testVersionKey).
		Return("0", nil).Once()

	cacheStore.On("Get", mock.Anything, key).
		Return(string(cachedData), nil).Once()

	usecase := NewProductUsecaseWithCache(repo, cacheStore, time.Minute)

	result, err := usecase.FindAllAfterID(0, 10)

	assert.NoError(t, err)
	assert.Equal(t, products, result)

	cacheStore.AssertExpectations(t)
	repo.AssertNotCalled(t, "FindAllAfterID", mock.Anything, mock.Anything)
}

// Cache Miss
func TestProductUsecase_FindAllAfterID_CacheMiss(t *testing.T) {
	repo := new(MockProductRepository)
	cacheStore := new(MockCacheStore)

	products := []models.Product{
		{ID: 1, Name: "Coffee", Price: 150, Stock: 10},
	}

	key := testCursorKey("0", 0, 10)
	ttl := time.Minute

	cacheStore.On("Get", mock.Anything, testVersionKey).
		Return("0", nil).Once()

	cacheStore.On("Get", mock.Anything, key).
		Return("", redis.Nil).Once()

	repo.On("FindAllAfterID", uint(0), 10).
		Return(products, nil).Once()

	cacheStore.On("Get", mock.Anything, testVersionKey).
		Return("0", nil).Once()

	cacheStore.On("Set", mock.Anything, key, mock.Anything, ttl).
		Return(nil).Once()

	usecase := NewProductUsecaseWithCache(repo, cacheStore, ttl)

	result, err := usecase.FindAllAfterID(0, 10)

	assert.NoError(t, err)
	assert.Equal(t, products, result)

	repo.AssertExpectations(t)
	cacheStore.AssertExpectations(t)
}

// Redis cache read error: fallback to PostgreSQL.
func TestProductUsecase_FindAllAfterID_CacheError(t *testing.T) {
	repo := new(MockProductRepository)
	cacheStore := new(MockCacheStore)

	products := []models.Product{
		{ID: 1, Name: "Coffee", Price: 150, Stock: 10},
	}

	key := testCursorKey("0", 0, 10)
	ttl := time.Minute

	cacheStore.On("Get", mock.Anything, testVersionKey).
		Return("0", nil).Once()

	cacheStore.On("Get", mock.Anything, key).
		Return("", errors.New("redis connection failed")).Once()

	repo.On("FindAllAfterID", uint(0), 10).
		Return(products, nil).Once()

	cacheStore.On("Get", mock.Anything, testVersionKey).
		Return("0", nil).Once()

	cacheStore.On("Set", mock.Anything, key, mock.Anything, ttl).
		Return(errors.New("redis connection failed")).Once()

	usecase := NewProductUsecaseWithCache(repo, cacheStore, ttl)

	result, err := usecase.FindAllAfterID(0, 10)

	assert.NoError(t, err)
	assert.Equal(t, products, result)

	repo.AssertExpectations(t)
	cacheStore.AssertExpectations(t)
}

// Version read error: bypass cache and read PostgreSQL.
func TestProductUsecase_FindAllAfterID_VersionError(t *testing.T) {
	repo := new(MockProductRepository)
	cacheStore := new(MockCacheStore)

	products := []models.Product{
		{ID: 1, Name: "Coffee"},
	}

	cacheStore.On("Get", mock.Anything, testVersionKey).
		Return("", errors.New("redis unavailable")).Once()

	repo.On("FindAllAfterID", uint(0), 10).
		Return(products, nil).Once()

	usecase := NewProductUsecaseWithCache(repo, cacheStore, time.Minute)

	result, err := usecase.FindAllAfterID(0, 10)

	assert.NoError(t, err)
	assert.Equal(t, products, result)

	cacheStore.AssertExpectations(t)
	repo.AssertExpectations(t)
	cacheStore.AssertNotCalled(t, "Set", mock.Anything, mock.Anything, mock.Anything, mock.Anything)
}

// Version changed during database query: do not write stale data to cache.
func TestProductUsecase_FindAllAfterID_VersionChangedDuringQuery(t *testing.T) {
	repo := new(MockProductRepository)
	cacheStore := new(MockCacheStore)

	products := []models.Product{
		{ID: 1, Name: "Old Coffee"},
	}

	key := testCursorKey("0", 0, 10)

	cacheStore.On("Get", mock.Anything, testVersionKey).
		Return("0", nil).Once()

	cacheStore.On("Get", mock.Anything, key).
		Return("", redis.Nil).Once()

	repo.On("FindAllAfterID", uint(0), 10).
		Return(products, nil).Once()

	// Another request changes the version while this query is running.
	cacheStore.On("Get", mock.Anything, testVersionKey).
		Return("1", nil).Once()

	usecase := NewProductUsecaseWithCache(repo, cacheStore, time.Minute)

	result, err := usecase.FindAllAfterID(0, 10)

	assert.NoError(t, err)
	assert.Equal(t, products, result)

	cacheStore.AssertExpectations(t)
	repo.AssertExpectations(t)

	cacheStore.AssertNotCalled(
		t,
		"Set",
		mock.Anything,
		mock.Anything,
		mock.Anything,
		mock.Anything,
	)
}

// Create increments cache version.
func TestProductUsecase_Create_InvalidatesCache(t *testing.T) {
	repo := new(MockProductRepository)
	cacheStore := new(MockCacheStore)

	product := &models.Product{
		Name: "Coffee", Price: 150, Stock: 10,
	}

	repo.On("Create", product).Return(nil).Once()

	cacheStore.On("Incr", mock.Anything, testVersionKey).
		Return(int64(1), nil).Once()

	usecase := NewProductUsecaseWithCache(repo, cacheStore, time.Minute)

	err := usecase.Create(product)

	assert.NoError(t, err)
	repo.AssertExpectations(t)
	cacheStore.AssertExpectations(t)
	cacheStore.AssertNotCalled(t, "DelPattern", mock.Anything, mock.Anything)
}

// Update increments cache version.
func TestProductUsecase_Update_InvalidatesCache(t *testing.T) {
	repo := new(MockProductRepository)
	cacheStore := new(MockCacheStore)

	existingProduct := &models.Product{
		ID: 1, Name: "Old Coffee", Price: 100, Stock: 5,
	}

	updatedProduct := &models.Product{
		Name: "New Coffee", Price: 200, Stock: 20,
	}

	repo.On("FindByID", uint(1)).
		Return(existingProduct, nil).Once()

	repo.On("Update", existingProduct).
		Return(nil).Once()

	cacheStore.On("Incr", mock.Anything, testVersionKey).
		Return(int64(1), nil).Once()

	usecase := NewProductUsecaseWithCache(repo, cacheStore, time.Minute)

	err := usecase.Update(1, updatedProduct)

	assert.NoError(t, err)
	assert.Equal(t, "New Coffee", existingProduct.Name)
	assert.Equal(t, float64(200), existingProduct.Price)
	assert.Equal(t, 20, existingProduct.Stock)

	repo.AssertExpectations(t)
	cacheStore.AssertExpectations(t)
	cacheStore.AssertNotCalled(t, "DelPattern", mock.Anything, mock.Anything)
}

// Delete increments cache version.
func TestProductUsecase_Delete_InvalidatesCache(t *testing.T) {
	repo := new(MockProductRepository)
	cacheStore := new(MockCacheStore)

	repo.On("Delete", uint(1)).Return(nil).Once()

	cacheStore.On("Incr", mock.Anything, testVersionKey).
		Return(int64(1), nil).Once()

	usecase := NewProductUsecaseWithCache(repo, cacheStore, time.Minute)

	err := usecase.Delete(1)

	assert.NoError(t, err)

	repo.AssertExpectations(t)
	cacheStore.AssertExpectations(t)
	cacheStore.AssertNotCalled(t, "DelPattern", mock.Anything, mock.Anything)
}

// Redis INCR error must not make Create fail.
func TestProductUsecase_Create_CacheVersionError(t *testing.T) {
	repo := new(MockProductRepository)
	cacheStore := new(MockCacheStore)

	product := &models.Product{Name: "Coffee"}

	repo.On("Create", product).Return(nil).Once()

	cacheStore.On("Incr", mock.Anything, testVersionKey).
		Return(int64(0), errors.New("redis unavailable")).Once()

	usecase := NewProductUsecaseWithCache(repo, cacheStore, time.Minute)

	err := usecase.Create(product)

	assert.NoError(t, err)
	repo.AssertExpectations(t)
	cacheStore.AssertExpectations(t)
}

func TestProductUsecase_FindAll_OffsetCacheHit(t *testing.T) {
	repo := new(MockProductRepository)
	cacheStore := new(MockCacheStore)

	products := []models.Product{
		{ID: 1, Name: "Coffee", Price: 150},
	}
	cachedData, err := json.Marshal(struct {
		Products []models.Product `json:"products"`
		Total    int64            `json:"total"`
	}{
		Products: products,
		Total:    100000,
	})
	assert.NoError(t, err)

	key := testOffsetKey("0", 1, 10)

	cacheStore.On("Get", mock.Anything, testVersionKey).
		Return("0", nil).Once()
	cacheStore.On("Get", mock.Anything, key).
		Return(string(cachedData), nil).Once()

	usecase := NewProductUsecaseWithCache(repo, cacheStore, time.Minute)

	result, total, err := usecase.FindAll(1, 10)

	assert.NoError(t, err)
	assert.Equal(t, products, result)
	assert.Equal(t, int64(100000), total)

	repo.AssertNotCalled(t, "FindAll", mock.Anything, mock.Anything)
	cacheStore.AssertExpectations(t)
}

func TestProductUsecase_FindAll_OffsetCacheMiss(t *testing.T) {
	repo := new(MockProductRepository)
	cacheStore := new(MockCacheStore)

	products := []models.Product{
		{ID: 1, Name: "Coffee", Price: 150},
	}
	const ttl = time.Minute
	key := testOffsetKey("0", 1, 10)

	cacheStore.On("Get", mock.Anything, testVersionKey).
		Return("0", nil).Once()

	cacheStore.On("Get", mock.Anything, key).
		Return("", redis.Nil).Once()

	repo.On("FindAll", 1, 10).
		Return(products, int64(100000), nil).Once()

	cacheStore.On("Get", mock.Anything, testVersionKey).
		Return("0", nil).Once()

	cacheStore.On("Set", mock.Anything, key, mock.Anything, ttl).
		Return(nil).Once()

	usecase := NewProductUsecaseWithCache(repo, cacheStore, ttl)

	result, total, err := usecase.FindAll(1, 10)

	assert.NoError(t, err)
	assert.Equal(t, products, result)
	assert.Equal(t, int64(100000), total)

	repo.AssertExpectations(t)
	cacheStore.AssertExpectations(t)
}

func TestProductUsecase_FindAll_OffsetCacheError(t *testing.T) {
	repo := new(MockProductRepository)
	cacheStore := new(MockCacheStore)

	products := []models.Product{
		{ID: 1, Name: "Coffee"},
	}
	const ttl = time.Minute
	key := testOffsetKey("0", 1, 10)

	cacheStore.On("Get", mock.Anything, testVersionKey).
		Return("0", nil).Once()

	cacheStore.On("Get", mock.Anything, key).
		Return("", errors.New("redis connection failed")).Once()

	repo.On("FindAll", 1, 10).
		Return(products, int64(100), nil).Once()

	cacheStore.On("Get", mock.Anything, testVersionKey).
		Return("0", nil).Once()

	cacheStore.On("Set", mock.Anything, key, mock.Anything, ttl).
		Return(errors.New("redis connection failed")).Once()

	usecase := NewProductUsecaseWithCache(repo, cacheStore, ttl)

	result, total, err := usecase.FindAll(1, 10)

	assert.NoError(t, err)
	assert.Equal(t, products, result)
	assert.Equal(t, int64(100), total)

	repo.AssertExpectations(t)
	cacheStore.AssertExpectations(t)
}

func TestProductUsecase_FindAll_OffsetVersionChanged(t *testing.T) {
	repo := new(MockProductRepository)
	cacheStore := new(MockCacheStore)

	products := []models.Product{
		{ID: 1, Name: "Coffee"},
	}
	key := testOffsetKey("0", 1, 10)

	cacheStore.On("Get", mock.Anything, testVersionKey).
		Return("0", nil).Once()

	cacheStore.On("Get", mock.Anything, key).
		Return("", redis.Nil).Once()

	repo.On("FindAll", 1, 10).
		Return(products, int64(100), nil).Once()

	cacheStore.On("Get", mock.Anything, testVersionKey).
		Return("1", nil).Once()

	usecase := NewProductUsecaseWithCache(repo, cacheStore, time.Minute)

	result, total, err := usecase.FindAll(1, 10)

	assert.NoError(t, err)
	assert.Equal(t, products, result)
	assert.Equal(t, int64(100), total)

	repo.AssertExpectations(t)
	cacheStore.AssertExpectations(t)
	cacheStore.AssertNotCalled(
		t,
		"Set",
		mock.Anything,
		mock.Anything,
		mock.Anything,
		mock.Anything,
	)
}
