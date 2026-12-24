package usecase

import (
	"log"
	"time"

	"github.com/COPXD/product-service/infrastructure/cache/store"
	"github.com/COPXD/product-service/internal/product/cache"
	"github.com/COPXD/product-service/internal/product/domain"
)

type ProductUsecase interface {
	Create(product *domain.Product) error
	FindAll(page, limit int) ([]domain.Product, int64, error)
	FindAllAfterID(afterID uint, limit int) ([]domain.Product, error)
	FindByID(id uint) (*domain.Product, error)
	Update(id uint, product *domain.Product) error
	Delete(id uint) error
}

type productUsecase struct {
	repo         domain.ProductRepository
	productCache *cache.ProductCache
}

func NewProductUsecase(repo domain.ProductRepository) ProductUsecase {
	return &productUsecase{
		repo: repo,
	}
}

func NewProductUsecaseWithCache(
	repo domain.ProductRepository,
	cacheStore store.CacheStore,
	ttl time.Duration,
) ProductUsecase {
	return &productUsecase{
		repo:         repo,
		productCache: cache.NewProductCache(cacheStore, ttl),
	}
}

func (u *productUsecase) Create(product *domain.Product) error {
	if err := u.repo.Create(product); err != nil {
		return err
	}

	u.invalidateProductCache()
	return nil
}

func (u *productUsecase) FindAll(
	page, limit int,
) ([]domain.Product, int64, error) {
	if u.productCache == nil || !u.productCache.Enabled() {
		return u.repo.FindAll(page, limit)
	}

	version, err := u.productCache.GetVersion()
	if err != nil {
		log.Printf("Warning: Redis version read failed: %v", err)
		return u.repo.FindAll(page, limit)
	}

	if products, total, found := u.productCache.GetOffset(
		version,
		page,
		limit,
	); found {
		return products, total, nil
	}

	products, total, err := u.repo.FindAll(page, limit)
	if err != nil {
		return nil, 0, err
	}

	currentVersion, err := u.productCache.GetVersion()
	if err != nil {
		log.Printf("Warning: Redis version recheck failed: %v", err)
		return products, total, nil
	}

	if currentVersion != version {
		log.Printf(
			"Warning: Cache version changed during query; skip cache write (old=%s new=%s)",
			version,
			currentVersion,
		)
		return products, total, nil
	}

	u.productCache.SetOffset(version, page, limit, products, total)

	return products, total, nil
}

func (u *productUsecase) FindAllAfterID(
	afterID uint,
	limit int,
) ([]domain.Product, error) {
	if u.productCache == nil || !u.productCache.Enabled() {
		return u.repo.FindAllAfterID(afterID, limit)
	}

	version, err := u.productCache.GetVersion()
	if err != nil {
		log.Printf("Warning: Redis version read failed: %v", err)
		return u.repo.FindAllAfterID(afterID, limit)
	}

	if products, found := u.productCache.GetCursor(version, afterID, limit); found {
		return products, nil
	}

	products, err := u.repo.FindAllAfterID(afterID, limit)
	if err != nil {
		return nil, err
	}

	currentVersion, err := u.productCache.GetVersion()
	if err != nil {
		log.Printf("Warning: Redis version recheck failed: %v", err)
		return products, nil
	}

	if currentVersion != version {
		log.Printf(
			"Warning: Cache version changed during query; skip cache write (old=%s new=%s)",
			version,
			currentVersion,
		)
		return products, nil
	}

	u.productCache.SetCursor(version, afterID, limit, products)
	return products, nil
}

func (u *productUsecase) FindByID(id uint) (*domain.Product, error) {
	return u.repo.FindByID(id)
}

func (u *productUsecase) Update(id uint, product *domain.Product) error {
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

	u.invalidateProductCache()
	return nil
}

func (u *productUsecase) Delete(id uint) error {
	if err := u.repo.Delete(id); err != nil {
		return err
	}

	u.invalidateProductCache()
	return nil
}

// invalidateProductCache increments the version instead of deleting all keys.
func (u *productUsecase) invalidateProductCache() {
	if u.productCache == nil {
		return
	}

	u.productCache.Invalidate()
}

var _ ProductUsecase = (*productUsecase)(nil)
