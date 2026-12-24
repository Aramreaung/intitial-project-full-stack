package domain

type ProductRepository interface {
	Create(product *Product) error

	// Offset Pagination (existing)
	FindAll(page, limit int) ([]Product, int64, error)

	// Keyset Pagination (new)
	FindAllAfterID(afterID uint, limit int) ([]Product, error)

	FindByID(id uint) (*Product, error)
	Update(product *Product) error
	Delete(id uint) error
}
