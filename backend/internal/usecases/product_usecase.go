package usecases

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/COPXD/golang-postgres/cache"
	"github.com/COPXD/golang-postgres/internal/models"
	"github.com/COPXD/golang-postgres/internal/repositories"
	"github.com/redis/go-redis/v9"
)

type productUsecase struct {
	repo       repositories.ProductRepository
	cacheStore cache.Store
	cacheTTL   time.Duration
}

const cacheTimeout = 200 * time.Millisecond

func NewProductUsecase(repo repositories.ProductRepository) ProductUsecase {
	return &productUsecase{
		repo: repo,
	}
}

func NewProductUsecaseWithCache(
	repo repositories.ProductRepository,
	cacheStore cache.Store,
	ttl time.Duration,
) ProductUsecase {
	return &productUsecase{
		repo:       repo,
		cacheStore: cacheStore,
		cacheTTL:   ttl,
	}
}

func (u *productUsecase) Create(product *models.Product) error {
	if err := u.repo.Create(product); err != nil {
		return err
	}

	u.invalidateCursorCache()
	return nil
}

func (u *productUsecase) FindAll(page, limit int) ([]models.Product, int64, error) {
	return u.repo.FindAll(page, limit)
}

func (u *productUsecase) FindAllAfterID(
	afterID uint,
	limit int,
) ([]models.Product, error) {
	key := fmt.Sprintf("products:cursor:after:%d:limit:%d", afterID, limit)

	// Cache disabled: read directly from PostgreSQL.
	if u.cacheStore == nil || u.cacheTTL <= 0 {
		return u.repo.FindAllAfterID(afterID, limit)
	}

	// Try Redis first.
	ctx, cancel := context.WithTimeout(context.Background(), cacheTimeout)
	cached, err := u.cacheStore.Get(ctx, key)
	cancel()

	if err == nil {
		var products []models.Product

		if jsonErr := json.Unmarshal([]byte(cached), &products); jsonErr == nil {
			return products, nil
		}

		// Invalid cached JSON: remove the corrupted entry.
		u.deleteCacheKey(key)
	} else if err != redis.Nil {
		log.Printf("Warning: Redis cache read failed: %v", err)
	}

	// Cache miss or Redis error: query PostgreSQL.
	products, err := u.repo.FindAllAfterID(afterID, limit)
	if err != nil {
		return nil, err
	}

	// Save the result to Redis.
	data, err := json.Marshal(products)
	if err == nil {
		ctx, cancel = context.WithTimeout(context.Background(), cacheTimeout)
		cacheErr := u.cacheStore.Set(ctx, key, string(data), u.cacheTTL)
		cancel()

		if cacheErr != nil {
			log.Printf("Warning: Redis cache write failed: %v", cacheErr)
		}
	}

	return products, nil
}

func (u *productUsecase) FindByID(id uint) (*models.Product, error) {
	return u.repo.FindByID(id)
}

func (u *productUsecase) Update(id uint, product *models.Product) error {
	existingProduct, err := u.repo.FindByID(id)
	if err != nil {
		return err
	}

	existingProduct.Name = product.Name
	existingProduct.Description = product.Description
	existingProduct.Price = product.Price
	existingProduct.Stock = product.Stock

	if err := u.repo.Update(existingProduct); err != nil {
		return err
	}

	u.invalidateCursorCache()
	return nil
}

func (u *productUsecase) Delete(id uint) error {
	if err := u.repo.Delete(id); err != nil {
		return err
	}

	u.invalidateCursorCache()
	return nil
}

func (u *productUsecase) invalidateCursorCache() {
	if u.cacheStore == nil {
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), cacheTimeout)
	defer cancel()

	if err := u.cacheStore.DelPattern(ctx, "products:cursor:*"); err != nil {
		log.Printf("Warning: Redis cache invalidation failed: %v", err)
	}
}

func (u *productUsecase) deleteCacheKey(key string) {
	ctx, cancel := context.WithTimeout(context.Background(), cacheTimeout)
	defer cancel()

	if err := u.cacheStore.Del(ctx, key); err != nil {
		log.Printf("Warning: Redis cache deletion failed: %v", err)
	}
}

var _ ProductUsecase = (*productUsecase)(nil)
