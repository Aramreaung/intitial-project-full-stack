package database

import (
	"context"
	"fmt"
	"time"

	"github.com/COPXD/product-service/config"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

const connectionTimeout = 5 * time.Second

func Connect(cfg *config.Config) (*gorm.DB, error) {
	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		cfg.DBHost,
		cfg.DBPort,
		cfg.DBUser,
		cfg.DBPassword,
		cfg.DBName,
		cfg.DBSSLMode,
	)

	return connectWithDialector(postgres.Open(dsn), cfg)
}

func connectWithDialector(
	dialector gorm.Dialector,
	cfg *config.Config,
) (*gorm.DB, error) {
	db, err := gorm.Open(dialector, &gorm.Config{
		DisableAutomaticPing: true,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to connect database: %w", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("failed to get SQL database: %w", err)
	}

	// Connection Pool Configuration
	sqlDB.SetMaxOpenConns(cfg.DBMaxOpenConns)
	sqlDB.SetMaxIdleConns(cfg.DBMaxIdleConns)
	sqlDB.SetConnMaxLifetime(
		time.Duration(cfg.DBConnMaxLifetime) * time.Minute,
	)
	sqlDB.SetConnMaxIdleTime(
		time.Duration(cfg.DBConnMaxIdleTime) * time.Minute,
	)

	// Verify Database Connection with Timeout
	ctx, cancel := context.WithTimeout(
		context.Background(),
		connectionTimeout,
	)
	defer cancel()

	if err := sqlDB.PingContext(ctx); err != nil {
		_ = sqlDB.Close()
		return nil, fmt.Errorf("database ping failed: %w", err)
	}

	return db, nil
}
