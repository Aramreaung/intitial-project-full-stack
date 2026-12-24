package main

import (
	"log"
	"runtime"
	"time"

	"github.com/COPXD/golang-postgres/config"
	"github.com/COPXD/golang-postgres/infrastructure/cache"
	"github.com/COPXD/golang-postgres/infrastructure/cache/store"
	"github.com/COPXD/golang-postgres/infrastructure/database"
	"github.com/COPXD/golang-postgres/internal/product/domain"
	"github.com/COPXD/golang-postgres/internal/product/handler"
	"github.com/COPXD/golang-postgres/internal/product/repository"
	"github.com/COPXD/golang-postgres/internal/product/usecase"
	"github.com/COPXD/golang-postgres/internal/shared"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func startRuntimeMonitor() {
	ticker := time.NewTicker(10 * time.Second)

	go func() {
		defer ticker.Stop()

		for range ticker.C {
			var mem runtime.MemStats
			runtime.ReadMemStats(&mem)

			log.Printf(
				"[RUNTIME] Alloc=%.2fMB HeapInuse=%.2fMB Sys=%.2fMB NumGC=%d Goroutines=%d",
				float64(mem.Alloc)/1024/1024,
				float64(mem.HeapInuse)/1024/1024,
				float64(mem.Sys)/1024/1024,
				mem.NumGC,
				runtime.NumGoroutine(),
			)
		}
	}()
}

func main() {
	log.Printf(
		"Go Runtime: NumCPU=%d, GOMAXPROCS=%d",
		runtime.NumCPU(),
		runtime.GOMAXPROCS(0),
	)
	// 1. Load configuration
	cfg := config.LoadConfig()

	// 2. Connect PostgreSQL
	db, err := database.Connect(cfg)
	if err != nil {
		log.Printf("PostgreSQL connection failed: %v", err)
		return
	}

	log.Println("PostgreSQL connected")
	var mem runtime.MemStats
	runtime.ReadMemStats(&mem)

	log.Printf(
		"Go Memory: Alloc=%.2f MB, Sys=%.2f MB, NumGC=%d, NumGoroutine=%d",
		float64(mem.Alloc)/1024/1024,
		float64(mem.Sys)/1024/1024,
		mem.NumGC,
		runtime.NumGoroutine(),
	)
	// 3. Benchmark database migration
	if cfg.BenchmarkAutoMigrate {
		if cfg.DBHost != "benchmark-db" ||
			cfg.DBName != "benchmark" ||
			cfg.DBUser != "benchmark" {

			log.Println("Refusing benchmark AutoMigrate outside benchmark database")
			return
		}

		if err := db.AutoMigrate(&domain.Product{}); err != nil {
			log.Printf("Benchmark migration failed: %v", err)
			return
		}

		log.Println("Benchmark database migration completed")
	}

	// 4. Initialize Repository
	productRepo := repository.NewPostgresProductRepository(db)

	// 5. Initialize Usecase with optional Redis Cache
	var productUsecase usecase.ProductUsecase

	if cfg.CacheEnabled {
		redisClient, err := cache.NewRedisClient(cfg)
		if err != nil {
			log.Printf("Redis connection failed: %v", err)
			return
		}

		defer func() {
			if err := redisClient.Close(); err != nil {
				log.Printf("Redis close failed: %v", err)
			} else {
				log.Println("Redis connection closed")
			}
		}()

		cacheStore := store.NewRedisStore(redisClient)
		cacheTTL := time.Duration(cfg.RedisTTL) * time.Second

		productUsecase = usecase.NewProductUsecaseWithCache(
			productRepo,
			cacheStore,
			cacheTTL,
		)

		log.Println("Cache enabled: Redis")
	} else {
		productUsecase = usecase.NewProductUsecase(productRepo)

		log.Println("Cache disabled: PostgreSQL only")
	}
	startRuntimeMonitor()

	// 6. Initialize Handlers
	productHandler := handler.NewProductHandler(productUsecase)
	healthHandler := shared.NewHealthHandler(db)

	// 7. Configure Gin
	gin.SetMode(gin.ReleaseMode)
	router := gin.Default()

	// 8. Configure CORS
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

	// 9. Configure Trusted Proxies
	//
	// nil means Gin will not trust forwarded headers from proxies.
	// If this API runs behind Nginx and needs the real client IP,
	// configure the actual trusted Docker network CIDR here.
	if err := router.SetTrustedProxies(cfg.TrustedProxies); err != nil {
		log.Fatalf("Trusted proxies configuration failed: %v", err)
	}

	log.Printf("Trusted proxies configured: %v", cfg.TrustedProxies)

	// 10. Register Routes
	shared.SetupRoutes(
		router,
		productHandler,
		healthHandler,
	)

	// 11. Start HTTP Server
	log.Printf("Server running on :%s", cfg.Port)

	if err := router.Run(":" + cfg.Port); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}
