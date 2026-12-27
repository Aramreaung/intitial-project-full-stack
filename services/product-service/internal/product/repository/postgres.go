package repository

import (
	"errors"
	"fmt"

	"github.com/COPXD/product-service/internal/product/domain"

	"gorm.io/gorm"
)

var (
	ErrInvalidPage  = errors.New("page must be positive")
	ErrInvalidLimit = errors.New("limit must be positive")
	ErrPageTooLarge = errors.New("page is too large")
	ErrInvalidID    = errors.New("id must be positive")
	ErrNilProduct   = errors.New("product must not be nil")
)

type productRepository struct {
	db *gorm.DB
}

func NewPostgresProductRepository(db *gorm.DB) domain.ProductRepository {
	return &productRepository{
		db: db,
	}
}

func (r *productRepository) Create(product *domain.Product) error {
	if product == nil {
		return ErrNilProduct
	}

	if err := r.db.Create(product).Error; err != nil {
		return fmt.Errorf("create product: %w", err)
	}

	return nil
}

func (r *productRepository) FindAll(
	page, limit int,
) ([]domain.Product, int64, error) {
	if page < 1 {
		return nil, 0, ErrInvalidPage
	}

	if limit < 1 {
		return nil, 0, ErrInvalidLimit
	}

	maxInt := int(^uint(0) >> 1)

	if page-1 > maxInt/limit {
		return nil, 0, ErrPageTooLarge
	}

	offset := (page - 1) * limit

	var total int64

	if err := r.db.Model(&domain.Product{}).Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("count products: %w", err)
	}

	products := make([]domain.Product, 0)

	err := r.db.
		Order("id ASC").
		Offset(offset).
		Limit(limit).
		Find(&products).Error

	if err != nil {
		return nil, 0, fmt.Errorf("find products: %w", err)
	}

	return products, total, nil
}

func (r *productRepository) FindByID(id uint) (*domain.Product, error) {
	if id == 0 {
		return nil, ErrInvalidID
	}

	var product domain.Product

	if err := r.db.First(&product, id).Error; err != nil {
		return nil, fmt.Errorf("find product by ID: %w", err)
	}

	return &product, nil
}

func (r *productRepository) Update(product *domain.Product) error {
	if product == nil {
		return ErrNilProduct
	}

	if product.ID == 0 {
		return ErrInvalidID
	}

	result := r.db.
		Model(&domain.Product{}).
		Where("id = ?", product.ID).
		Select("Name", "Description", "Price", "Stock").
		Updates(product)

	if result.Error != nil {
		return fmt.Errorf("update product: %w", result.Error)
	}

	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}

	return nil
}

func (r *productRepository) Delete(id uint) error {
	if id == 0 {
		return ErrInvalidID
	}

	result := r.db.Delete(&domain.Product{}, id)

	if result.Error != nil {
		return fmt.Errorf("delete product: %w", result.Error)
	}

	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}

	return nil
}

func (r *productRepository) FindAllAfterID(
	afterID uint,
	limit int,
) ([]domain.Product, error) {
	if limit < 1 {
		return nil, ErrInvalidLimit
	}

	products := make([]domain.Product, 0)

	err := r.db.
		Where("id > ?", afterID).
		Order("id ASC").
		Limit(limit).
		Find(&products).Error

	if err != nil {
		return nil, fmt.Errorf("find products after ID: %w", err)
	}

	return products, nil
}

var _ domain.ProductRepository = (*productRepository)(nil)
