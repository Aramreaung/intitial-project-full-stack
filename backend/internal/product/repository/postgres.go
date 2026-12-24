package repository

import (
	"errors"

	"github.com/COPXD/golang-postgres/internal/product/domain"

	"gorm.io/gorm"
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
	return r.db.Create(product).Error
}

func (r *productRepository) FindAll(page, limit int) ([]domain.Product, int64, error) {
	if page < 1 || limit < 1 {
		return nil, 0, errors.New("page and limit must be positive")
	}

	maxInt := int(^uint(0) >> 1)
	if page-1 > maxInt/limit {
		return nil, 0, errors.New("page is too large")
	}

	var total int64
	if err := r.db.Model(&domain.Product{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	products := make([]domain.Product, 0)
	offset := (page - 1) * limit
	err := r.db.Order("id ASC").Offset(offset).Limit(limit).Find(&products).Error
	return products, total, err
}

func (r *productRepository) FindByID(id uint) (*domain.Product, error) {
	var product domain.Product

	err := r.db.First(&product, id).Error
	if err != nil {
		return nil, err
	}

	return &product, nil
}

func (r *productRepository) Update(product *domain.Product) error {
	return r.db.Save(product).Error
}

func (r *productRepository) Delete(id uint) error {
	return r.db.Delete(&domain.Product{}, id).Error
}

func (r *productRepository) FindAllAfterID(afterID uint, limit int) ([]domain.Product, error) {
	if limit < 1 {
		return nil, errors.New("limit must be positive")
	}

	products := make([]domain.Product, 0)

	err := r.db.
		Where("id > ?", afterID).
		Order("id ASC").
		Limit(limit).
		Find(&products).Error

	return products, err
}

var _ domain.ProductRepository = (*productRepository)(nil)
