package repository

import (
	"errors"
	"regexp"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func TestProductRepositoryDeleteRowsAffected(t *testing.T) {
	query := regexp.QuoteMeta(`UPDATE "products" SET "deleted_at"=$1 WHERE "products"."id" = $2 AND "products"."deleted_at" IS NULL`)

	for _, test := range []struct {
		name         string
		rowsAffected int64
		wantNotFound bool
		databaseErr  error
	}{
		{name: "active product soft deleted", rowsAffected: 1},
		{name: "missing or already soft deleted product", rowsAffected: 0, wantNotFound: true},
		{name: "database error", databaseErr: errors.New("database operation failed")},
	} {
		t.Run(test.name, func(t *testing.T) {
			sqlDB, mock, err := sqlmock.New()
			require.NoError(t, err)
			defer sqlDB.Close()

			db, err := gorm.Open(postgres.New(postgres.Config{Conn: sqlDB}), &gorm.Config{
				DisableAutomaticPing: true,
			})
			require.NoError(t, err)

			mock.ExpectBegin()

			expectation := mock.ExpectExec(query).
				WithArgs(sqlmock.AnyArg(), sqlmock.AnyArg())

			if test.databaseErr != nil {
				expectation.WillReturnError(test.databaseErr)
				mock.ExpectRollback()
			} else {
				expectation.WillReturnResult(sqlmock.NewResult(0, test.rowsAffected))
				mock.ExpectCommit()
			}

			repository := NewPostgresProductRepository(db)
			err = repository.Delete(42)

			if test.wantNotFound {
				require.ErrorIs(t, err, gorm.ErrRecordNotFound)
			} else if test.databaseErr != nil {
				require.ErrorIs(t, err, test.databaseErr)
				require.False(t, errors.Is(err, gorm.ErrRecordNotFound))
			} else {
				require.NoError(t, err)
			}

			require.NoError(t, mock.ExpectationsWereMet())
		})
	}
}
