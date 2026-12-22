package main

import (
	"log"
	"time"

	"github.com/COPXD/golang-postgres/cache"
	"github.com/COPXD/golang-postgres/config"
	"github.com/COPXD/golang-postgres/database"
	"github.com/COPXD/golang-postgres/internal/handlers"
	"github.com/COPXD/golang-postgres/internal/models"
	"github.com/COPXD/golang-postgres/internal/repositories"
	"github.com/COPXD/golang-postgres/internal/routes"
	"github.com/COPXD/golang-postgres/internal/usecases"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {
	// 1. Load Config
	cfg := config.LoadConfig()

	// 2. Connect PostgreSQL
	db, err := database.Connect(cfg)
	if err != nil {
		log.Printf("Failed to connect database: %v", err)
		return
	}
	log.Println("PostgreSQL connected")

	// 3. Benchmark Auto Migration
	if cfg.BenchmarkAutoMigrate {
		if cfg.DBHost != "benchmark-db" ||
			cfg.DBName != "benchmark" ||
			cfg.DBUser != "benchmark" {
			log.Println("Refusing benchmark AutoMigrate outside benchmark-db/benchmark")
			return
		}

		if err := db.AutoMigrate(&models.Product{}); err != nil {
			log.Printf("Failed to migrate benchmark database: %v", err)
			return
		}

		log.Println("Benchmark database migration completed")
	}

	// 4. Connect Redis
	redisClient, err := cache.NewRedisClient(cfg)

	if err != nil {
		log.Printf("Failed to connect Redis: %v", err)
		return
	}
	defer func() {
		if err := redisClient.Close(); err != nil {
			log.Printf("Failed to close Redis connection: %v", err)
		} else {
			log.Println("Redis connection closed")
		}
	}()

	log.Println("Redis connected")
	cacheStore := cache.NewRedisStore(redisClient)
	cacheTTL := time.Duration(cfg.RedisTTL) * time.Second

	// 5. Repository
	productRepo := repositories.NewProductRepository(db)

	// 6. Usecase
	productUsecase := usecases.NewProductUsecaseWithCache(
		productRepo,
		cacheStore,
		cacheTTL,
	)
	// 7. Handler
	productHandler := handlers.NewProductHandler(productUsecase)
	healthHandler := handlers.NewHealthHandler(db)

	// 8. Router
	router := gin.Default()

	router.Use(cors.New(cors.Config{
		AllowOrigins: []string{
			"http://localhost:5173",
		},
		AllowMethods: []string{
			"GET",
			"POST",
			"PUT",
			"DELETE",
			"OPTIONS",
		},
		AllowHeaders: []string{
			"Origin",
			"Content-Type",
			"Accept",
			"Authorization",
		},
		AllowCredentials: true,
	}))

	// 9. Routes
	routes.SetupRoutes(router, productHandler, healthHandler)

	// 10. Start Server
	log.Println("Server running on :" + cfg.Port)

	if err := router.Run(":" + cfg.Port); err != nil {
		log.Printf("Server stopped with error: %v", err)
	}
}
