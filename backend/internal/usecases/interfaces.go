package usecases

import "github.com/COPXD/golang-postgres/internal/models"

type ProductUsecase interface {
	Create(product *models.Product) error
	FindAll(page, limit int) ([]models.Product, int64, error)
	FindAllAfterID(afterID uint, limit int) ([]models.Product, error)
	FindByID(id uint) (*models.Product, error)
	Update(id uint, product *models.Product) error
	Delete(id uint) error
}
