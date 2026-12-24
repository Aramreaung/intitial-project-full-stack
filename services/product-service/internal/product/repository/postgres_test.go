package repository

import (
	"errors"
	"os"
	"testing"

	"github.com/COPXD/product-service/config"
	database "github.com/COPXD/product-service/infrastructure/database"
	"github.com/COPXD/product-service/internal/product/domain"
	"github.com/joho/godotenv"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

const testDatabaseName = "product_service_test_db"

func setupTestRepository(t *testing.T) (domain.ProductRepository, *gorm.DB) {
	t.Helper()

	// Load Product Service environment configuration.
	err := godotenv.Load("../../../.env")
	require.NoError(t, err, "failed to load Product Service .env")

	cfg := &config.Config{
		DBHost:     "127.0.0.1",
		DBPort:     os.Getenv("DB_PORT"),
		DBUser:     os.Getenv("DB_USER"),
		DBPassword: os.Getenv("DB_PASSWORD"),
		DBName:     testDatabaseName,
		DBSSLMode:  "disable",
	}

	// Validate required configuration.
	require.NotEmpty(t, cfg.DBPort, "DB_PORT is required")
	require.NotEmpty(t, cfg.DBUser, "DB_USER is required")
	require.NotEmpty(t, cfg.DBPassword, "DB_PASSWORD is required")

	db, err := database.Connect(cfg)
	require.NoError(t, err)

	// Verify database identity BEFORE any destructive operation.
	var currentDB string
	err = db.Raw("SELECT current_database()").Scan(&currentDB).Error
	require.NoError(t, err)

	require.Equal(
		t,
		testDatabaseName,
		currentDB,
		"SAFETY CHECK FAILED: refusing to modify unexpected database",
	)

	// Migration only after database verification.
	err = db.AutoMigrate(&domain.Product{})
	require.NoError(t, err)

	// Clean only the dedicated test database.
	err = db.Exec("TRUNCATE TABLE products RESTART IDENTITY").Error
	require.NoError(t, err)

	t.Cleanup(func() {
		// Clean test data after each test.
		db.Exec("TRUNCATE TABLE products RESTART IDENTITY")

		sqlDB, err := db.DB()
		if err == nil {
			sqlDB.Close()
		}
	})

	return NewPostgresProductRepository(db), db
}

func TestProductRepository_Create(t *testing.T) {
	repo, _ := setupTestRepository(t)

	product := &domain.Product{
		Name:        "Coffee",
		Description: "Arabica Coffee",
		Price:       150,
		Stock:       10,
	}

	err := repo.Create(product)

	assert.NoError(t, err)
	assert.NotZero(t, product.ID)
}

func TestProductRepository_FindAll(t *testing.T) {
	repo, _ := setupTestRepository(t)

	repo.Create(&domain.Product{Name: "Coffee", Price: 150})
	repo.Create(&domain.Product{Name: "Tea", Price: 100})

	products, total, err := repo.FindAll(1, 10)

	assert.NoError(t, err)
	assert.Len(t, products, 2)
	assert.Equal(t, int64(2), total)
}

func TestProductRepository_FindByID(t *testing.T) {
	repo, _ := setupTestRepository(t)

	product := &domain.Product{
		Name:  "Coffee",
		Price: 150,
	}

	err := repo.Create(product)
	require.NoError(t, err)

	result, err := repo.FindByID(product.ID)

	assert.NoError(t, err)
	assert.Equal(t, product.ID, result.ID)
	assert.Equal(t, "Coffee", result.Name)
}

func TestProductRepository_Update(t *testing.T) {
	repo, _ := setupTestRepository(t)

	product := &domain.Product{
		Name:  "Coffee",
		Price: 150,
		Stock: 10,
	}

	err := repo.Create(product)
	require.NoError(t, err)

	product.Name = "Premium Coffee"
	product.Price = 250

	err = repo.Update(product)
	assert.NoError(t, err)

	updated, err := repo.FindByID(product.ID)

	assert.NoError(t, err)
	assert.Equal(t, "Premium Coffee", updated.Name)
	assert.Equal(t, float64(250), updated.Price)
}

func TestProductRepository_Delete(t *testing.T) {
	repo, _ := setupTestRepository(t)

	product := &domain.Product{
		Name:  "Coffee",
		Price: 150,
	}

	err := repo.Create(product)
	require.NoError(t, err)

	err = repo.Delete(product.ID)
	assert.NoError(t, err)

	_, err = repo.FindByID(product.ID)

	assert.True(t, errors.Is(err, gorm.ErrRecordNotFound))
}
