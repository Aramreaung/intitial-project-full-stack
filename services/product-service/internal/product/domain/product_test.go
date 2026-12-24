package domain

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"gorm.io/gorm"
)

func TestProductFields(t *testing.T) {
	product := Product{
		ID:          1,
		Name:        "Coffee",
		Description: "Arabica Coffee",
		Price:       150,
		Stock:       10,
	}

	assert.Equal(t, uint(1), product.ID)
	assert.Equal(t, "Coffee", product.Name)
	assert.Equal(t, "Arabica Coffee", product.Description)
	assert.Equal(t, 150.0, product.Price)
	assert.Equal(t, 10, product.Stock)
}

func TestProductTableName(t *testing.T) {
	product := Product{}

	assert.Equal(t, "products", product.TableName())
}

func TestProductTimestamps(t *testing.T) {
	now := time.Now()

	product := Product{
		CreatedAt: now,
		UpdatedAt: now,
	}

	assert.Equal(t, now, product.CreatedAt)
	assert.Equal(t, now, product.UpdatedAt)
}

func TestProductDeletedAt(t *testing.T) {
	product := Product{
		DeletedAt: gorm.DeletedAt{},
	}

	assert.False(t, product.DeletedAt.Valid)
}
