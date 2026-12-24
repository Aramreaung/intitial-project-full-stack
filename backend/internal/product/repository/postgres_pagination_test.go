package repository

import (
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func TestProductRepository_FindAllPagination(t *testing.T) {
	sqlDB, mockDB, err := sqlmock.New()
	require.NoError(t, err)
	defer sqlDB.Close()

	db, err := gorm.Open(postgres.New(postgres.Config{Conn: sqlDB}), &gorm.Config{})
	require.NoError(t, err)

	mockDB.ExpectQuery(`SELECT count\(\*\) FROM "products".*`).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(3))
	mockDB.ExpectQuery(`SELECT \* FROM "products".*ORDER BY id ASC LIMIT \$1 OFFSET \$2`).
		WithArgs(2, 2).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "created_at", "updated_at", "deleted_at", "name", "description", "price", "stock",
		}).AddRow(3, time.Now(), time.Now(), nil, "Coffee", "Arabica", 150.0, 10))

	repo := NewPostgresProductRepository(db)
	products, total, err := repo.FindAll(2, 2)

	require.NoError(t, err)
	require.Equal(t, int64(3), total)
	require.Len(t, products, 1)
	require.Equal(t, "Coffee", products[0].Name)
	require.NoError(t, mockDB.ExpectationsWereMet())
}
