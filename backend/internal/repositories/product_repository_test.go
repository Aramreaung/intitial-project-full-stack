package repositories

import (
	"errors"
	"os"
	"testing"

	"github.com/COPXD/golang-postgres/config"
	"github.com/COPXD/golang-postgres/database"
	"github.com/COPXD/golang-postgres/internal/models"
	"github.com/joho/godotenv"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func setupTestRepository(t *testing.T) (ProductRepository, *gorm.DB) {
	t.Helper()

	// โหลด .env จาก backend/
	_ = godotenv.Load("../../.env")

	cfg := &config.Config{
		DBHost:     "localhost",
		DBPort:     "5432",
		DBUser:     os.Getenv("DB_USER"),
		DBPassword: os.Getenv("DB_PASSWORD"),
		DBName:     "golang_test",
		DBSSLMode:  "disable",
	}

	// บังคับใช้ PostgreSQL บนเครื่องและฐานข้อมูลสำหรับ Test เท่านั้น
	cfg.DBHost = "localhost"
	cfg.DBName = "golang_test"

	db, err := database.Connect(cfg)
	require.NoError(t, err)

	err = db.AutoMigrate(&models.Product{})
	require.NoError(t, err)

	// ล้างข้อมูลเฉพาะในฐานข้อมูล Test
	err = db.Exec("TRUNCATE TABLE products RESTART IDENTITY").Error
	require.NoError(t, err)

	t.Cleanup(func() {
		db.Exec("TRUNCATE TABLE products RESTART IDENTITY")
		sqlDB, err := db.DB()
		if err == nil {
			sqlDB.Close()
		}
	})

	return NewProductRepository(db), db
}

func TestProductRepository_Create(t *testing.T) {
	repo, _ := setupTestRepository(t)

	product := &models.Product{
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

	repo.Create(&models.Product{Name: "Coffee", Price: 150})
	repo.Create(&models.Product{Name: "Tea", Price: 100})

	products, total, err := repo.FindAll(1, 10)

	assert.NoError(t, err)
	assert.Len(t, products, 2)
	assert.Equal(t, int64(2), total)
}

func TestProductRepository_FindByID(t *testing.T) {
	repo, _ := setupTestRepository(t)

	product := &models.Product{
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

	product := &models.Product{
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

	product := &models.Product{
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
