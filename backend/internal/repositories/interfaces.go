package repositories

import "github.com/COPXD/golang-postgres/internal/models"

type ProductRepository interface {
	Create(product *models.Product) error

	// Offset Pagination (existing)
	FindAll(page, limit int) ([]models.Product, int64, error)

	// Keyset Pagination (new)
	FindAllAfterID(afterID uint, limit int) ([]models.Product, error)

	FindByID(id uint) (*models.Product, error)
	Update(product *models.Product) error
	Delete(id uint) error
}
