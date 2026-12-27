package repository

import (
	"errors"
	"fmt"
	"math"
	"regexp"
	"testing"
	"time"

	"github.com/COPXD/product-service/internal/product/domain"
	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func newMockRepository(t *testing.T) (
	domain.ProductRepository,
	sqlmock.Sqlmock,
) {
	t.Helper()

	sqlDB, mock, err := sqlmock.New()
	require.NoError(t, err)

	db, err := gorm.Open(
		postgres.New(postgres.Config{
			Conn: sqlDB,
		}),
		&gorm.Config{
			DisableAutomaticPing: true,
		},
	)
	require.NoError(t, err)

	t.Cleanup(func() {
		mock.ExpectClose()

		require.NoError(t, sqlDB.Close())
		require.NoError(t, mock.ExpectationsWereMet())
	})

	return NewPostgresProductRepository(db), mock
}

func productRows(products ...*domain.Product) *sqlmock.Rows {
	rows := sqlmock.NewRows([]string{
		"id",
		"created_at",
		"updated_at",
		"deleted_at",
		"name",
		"description",
		"price",
		"stock",
	})

	for _, product := range products {
		rows.AddRow(
			product.ID,
			product.CreatedAt,
			product.UpdatedAt,
			nil,
			product.Name,
			product.Description,
			product.Price,
			product.Stock,
		)
	}

	return rows
}

// -----------------------------------------------------------------------------
// Create
// -----------------------------------------------------------------------------

func TestProductRepository_Create(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		repo, mock := newMockRepository(t)

		product := &domain.Product{
			Name:        "Coffee",
			Description: "Arabica Coffee",
			Price:       150,
			Stock:       10,
		}
		mock.ExpectBegin()

		mock.ExpectQuery(
			regexp.QuoteMeta(`INSERT INTO "products"`),
		).
			WillReturnRows(
				sqlmock.NewRows([]string{"id"}).AddRow(1),
			)

		mock.ExpectCommit()

		err := repo.Create(product)

		require.NoError(t, err)
		require.Equal(t, uint(1), product.ID)
	})

	t.Run("nil product", func(t *testing.T) {
		repo, _ := newMockRepository(t)

		err := repo.Create(nil)

		require.ErrorIs(t, err, ErrNilProduct)
	})

	t.Run("database error", func(t *testing.T) {
		repo, mock := newMockRepository(t)

		dbErr := errors.New("database unavailable")

		mock.ExpectBegin()

		mock.ExpectQuery(
			regexp.QuoteMeta(`INSERT INTO "products"`),
		).WillReturnError(dbErr)

		mock.ExpectRollback()
		err := repo.Create(&domain.Product{
			Name: "Coffee",
		})

		require.ErrorIs(t, err, dbErr)
	})
}

// -----------------------------------------------------------------------------
// FindAll
// -----------------------------------------------------------------------------

func TestProductRepository_FindAll(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		repo, mock := newMockRepository(t)

		now := time.Now()

		mock.ExpectQuery(
			`SELECT count\(\*\) FROM "products"`,
		).
			WillReturnRows(
				sqlmock.NewRows([]string{"count"}).AddRow(2),
			)

		mock.ExpectQuery(
			`SELECT \* FROM "products"`,
		).
			WithArgs(10).
			WillReturnRows(productRows(
				&domain.Product{
					ID:        1,
					CreatedAt: now,
					UpdatedAt: now,
					Name:      "Coffee",
					Price:     150,
					Stock:     10,
				},
				&domain.Product{
					ID:        2,
					CreatedAt: now,
					UpdatedAt: now,
					Name:      "Tea",
					Price:     100,
					Stock:     20,
				},
			))

		products, total, err := repo.FindAll(1, 10)

		require.NoError(t, err)
		require.Len(t, products, 2)
		require.Equal(t, int64(2), total)
		require.Equal(t, "Coffee", products[0].Name)
	})

	t.Run("invalid page", func(t *testing.T) {
		repo, _ := newMockRepository(t)

		_, _, err := repo.FindAll(0, 10)

		require.ErrorIs(t, err, ErrInvalidPage)
	})

	t.Run("invalid limit", func(t *testing.T) {
		repo, _ := newMockRepository(t)

		_, _, err := repo.FindAll(1, 0)

		require.ErrorIs(t, err, ErrInvalidLimit)
	})

	t.Run("page overflow", func(t *testing.T) {
		repo, _ := newMockRepository(t)

		_, _, err := repo.FindAll(math.MaxInt, 2)

		require.ErrorIs(t, err, ErrPageTooLarge)
	})

	t.Run("count error", func(t *testing.T) {
		repo, mock := newMockRepository(t)

		dbErr := errors.New("count failed")

		mock.ExpectQuery(
			`SELECT count\(\*\) FROM "products"`,
		).WillReturnError(dbErr)

		_, _, err := repo.FindAll(1, 10)

		require.ErrorIs(t, err, dbErr)
	})

	t.Run("find error", func(t *testing.T) {
		repo, mock := newMockRepository(t)

		mock.ExpectQuery(
			`SELECT count\(\*\) FROM "products"`,
		).
			WillReturnRows(
				sqlmock.NewRows([]string{"count"}).AddRow(0),
			)

		dbErr := errors.New("query failed")

		mock.ExpectQuery(
			`SELECT \* FROM "products"`,
		).
			WithArgs(10).
			WillReturnError(dbErr)

		_, _, err := repo.FindAll(1, 10)

		require.ErrorIs(t, err, dbErr)
	})
}

// -----------------------------------------------------------------------------
// FindByID
// -----------------------------------------------------------------------------

func TestProductRepository_FindByID(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		repo, mock := newMockRepository(t)

		now := time.Now()

		mock.ExpectQuery(
			`SELECT \* FROM "products"`,
		).
			WithArgs(uint(1), 1).
			WillReturnRows(productRows(
				&domain.Product{
					ID:        1,
					CreatedAt: now,
					UpdatedAt: now,
					Name:      "Coffee",
					Price:     150,
					Stock:     10,
				},
			))

		product, err := repo.FindByID(1)

		require.NoError(t, err)
		require.Equal(t, uint(1), product.ID)
		require.Equal(t, "Coffee", product.Name)
	})

	t.Run("invalid ID", func(t *testing.T) {
		repo, _ := newMockRepository(t)

		_, err := repo.FindByID(0)

		require.ErrorIs(t, err, ErrInvalidID)
	})

	t.Run("not found", func(t *testing.T) {
		repo, mock := newMockRepository(t)

		mock.ExpectQuery(
			`SELECT \* FROM "products"`,
		).
			WithArgs(uint(999), 1).
			WillReturnRows(productRows())

		_, err := repo.FindByID(999)

		require.ErrorIs(t, err, gorm.ErrRecordNotFound)
	})

	t.Run("database error", func(t *testing.T) {
		repo, mock := newMockRepository(t)

		dbErr := errors.New("database unavailable")

		mock.ExpectQuery(
			`SELECT \* FROM "products"`,
		).
			WithArgs(uint(1), 1).
			WillReturnError(dbErr)

		_, err := repo.FindByID(1)

		require.ErrorIs(t, err, dbErr)
	})
}

// -----------------------------------------------------------------------------
// Update
// -----------------------------------------------------------------------------

func TestProductRepository_Update(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		repo, mock := newMockRepository(t)

		product := &domain.Product{
			ID:          1,
			Name:        "Premium Coffee",
			Description: "",
			Price:       0,
			Stock:       0,
		}

		mock.ExpectBegin()

		mock.ExpectExec(
			`UPDATE "products" SET`,
		).
			WithArgs(
				sqlmock.AnyArg(), // updated_at
				product.Name,
				product.Description,
				product.Price,
				product.Stock,
				product.ID,
			).
			WillReturnResult(sqlmock.NewResult(0, 1))

		mock.ExpectCommit()

		err := repo.Update(product)

		require.NoError(t, err)
	})

	t.Run("nil product", func(t *testing.T) {
		repo, _ := newMockRepository(t)

		err := repo.Update(nil)

		require.ErrorIs(t, err, ErrNilProduct)
	})

	t.Run("invalid ID", func(t *testing.T) {
		repo, _ := newMockRepository(t)

		err := repo.Update(&domain.Product{})

		require.ErrorIs(t, err, ErrInvalidID)
	})

	t.Run("not found", func(t *testing.T) {
		repo, mock := newMockRepository(t)

		mock.ExpectBegin()

		mock.ExpectExec(
			`UPDATE "products" SET`,
		).
			WillReturnResult(sqlmock.NewResult(0, 0))

		mock.ExpectCommit()

		err := repo.Update(&domain.Product{
			ID:   999,
			Name: "Missing",
		})

		require.ErrorIs(t, err, gorm.ErrRecordNotFound)
	})

	t.Run("database error", func(t *testing.T) {
		repo, mock := newMockRepository(t)

		dbErr := errors.New("update failed")

		mock.ExpectBegin()

		mock.ExpectExec(
			`UPDATE "products" SET`,
		).WillReturnError(dbErr)

		mock.ExpectRollback()

		err := repo.Update(&domain.Product{
			ID:   1,
			Name: "Coffee",
		})

		require.ErrorIs(t, err, dbErr)
	})
}

// -----------------------------------------------------------------------------
// Delete
// -----------------------------------------------------------------------------

func TestProductRepository_Delete(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		repo, mock := newMockRepository(t)

		mock.ExpectBegin()

		mock.ExpectExec(
			`UPDATE "products" SET`,
		).
			WithArgs(
				sqlmock.AnyArg(), // deleted_at
				uint(1),          // id
			).
			WillReturnResult(sqlmock.NewResult(0, 1))

		mock.ExpectCommit()

		err := repo.Delete(1)

		require.NoError(t, err)
	})

	t.Run("invalid ID", func(t *testing.T) {
		repo, _ := newMockRepository(t)

		err := repo.Delete(0)

		require.ErrorIs(t, err, ErrInvalidID)
	})

	t.Run("not found", func(t *testing.T) {
		repo, mock := newMockRepository(t)

		mock.ExpectBegin()

		mock.ExpectExec(
			`UPDATE "products" SET`,
		).
			WithArgs(
				sqlmock.AnyArg(),
				uint(999),
			).
			WillReturnResult(sqlmock.NewResult(0, 0))

		mock.ExpectCommit()

		err := repo.Delete(999)

		require.ErrorIs(t, err, gorm.ErrRecordNotFound)
	})

	t.Run("database error", func(t *testing.T) {
		repo, mock := newMockRepository(t)

		dbErr := errors.New("delete failed")

		mock.ExpectBegin()

		mock.ExpectExec(
			`UPDATE "products" SET`,
		).
			WithArgs(
				sqlmock.AnyArg(),
				uint(1),
			).
			WillReturnError(dbErr)

		mock.ExpectRollback()

		err := repo.Delete(1)

		require.ErrorIs(t, err, dbErr)
	})
}

// -----------------------------------------------------------------------------
// FindAllAfterID
// -----------------------------------------------------------------------------

func TestProductRepository_FindAllAfterID(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		repo, mock := newMockRepository(t)

		now := time.Now()

		mock.ExpectQuery(
			`SELECT \* FROM "products"`,
		).
			WithArgs(uint(5), 10).
			WillReturnRows(productRows(
				&domain.Product{
					ID:        6,
					CreatedAt: now,
					UpdatedAt: now,
					Name:      "Tea",
					Price:     100,
					Stock:     20,
				},
			))

		products, err := repo.FindAllAfterID(5, 10)

		require.NoError(t, err)
		require.Len(t, products, 1)
		require.Equal(t, uint(6), products[0].ID)
	})

	t.Run("empty result", func(t *testing.T) {
		repo, mock := newMockRepository(t)

		mock.ExpectQuery(
			`SELECT \* FROM "products"`,
		).
			WithArgs(uint(100), 10).
			WillReturnRows(productRows())

		products, err := repo.FindAllAfterID(100, 10)

		require.NoError(t, err)
		require.Empty(t, products)
	})

	t.Run("invalid limit", func(t *testing.T) {
		repo, _ := newMockRepository(t)

		_, err := repo.FindAllAfterID(0, 0)

		require.ErrorIs(t, err, ErrInvalidLimit)
	})

	t.Run("database error", func(t *testing.T) {
		repo, mock := newMockRepository(t)

		dbErr := errors.New("query failed")

		mock.ExpectQuery(
			`SELECT \* FROM "products"`,
		).
			WithArgs(uint(5), 10).
			WillReturnError(dbErr)

		_, err := repo.FindAllAfterID(5, 10)

		require.ErrorIs(t, err, dbErr)
	})
}

// Ensure test errors remain distinguishable through wrapping.
func TestProductRepository_ErrorWrapping(t *testing.T) {
	require.ErrorIs(
		t,
		fmt.Errorf("operation: %w", gorm.ErrRecordNotFound),
		gorm.ErrRecordNotFound,
	)
}
