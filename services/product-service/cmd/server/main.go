package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"runtime"
	"syscall"
	"time"

	"github.com/COPXD/product-service/config"
	"github.com/COPXD/product-service/infrastructure/cache"
	"github.com/COPXD/product-service/infrastructure/cache/store"
	"github.com/COPXD/product-service/infrastructure/database"
	"github.com/COPXD/product-service/internal/product/handler"
	"github.com/COPXD/product-service/internal/product/repository"
	"github.com/COPXD/product-service/internal/product/usecase"
	"github.com/COPXD/product-service/internal/shared"
	"github.com/COPXD/product-service/internal/shared/middleware"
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
	sqlDB, err := db.DB()
	if err != nil {
		log.Printf("Failed to get PostgreSQL connection: %v", err)
		return
	}

	defer func() {
		if err := sqlDB.Close(); err != nil {
			log.Printf("PostgreSQL close failed: %v", err)
		} else {
			log.Println("PostgreSQL connection closed")
		}
	}()
	var mem runtime.MemStats
	runtime.ReadMemStats(&mem)

	log.Printf(
		"Go Memory: Alloc=%.2f MB, Sys=%.2f MB, NumGC=%d, NumGoroutine=%d",
		float64(mem.Alloc)/1024/1024,
		float64(mem.Sys)/1024/1024,
		mem.NumGC,
		runtime.NumGoroutine(),
	)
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
	router := gin.New()
	router.Use(gin.Logger(), middleware.Recovery())

	// Security Headers
	router.Use(middleware.SecurityHeaders())

	// 8. Configure CORS
	router.Use(cors.New(cors.Config{
		AllowOrigins: []string{
			"http://localhost:5173",
		},

		AllowMethods: []string{
			http.MethodGet,
			http.MethodPost,
			http.MethodPut,
			http.MethodPatch,
			http.MethodDelete,
			http.MethodOptions,
		},

		AllowHeaders: []string{
			"Origin",
			"Content-Type",
			"Accept",
			"Authorization",
		},

		ExposeHeaders: []string{
			"Content-Length",
		},

		AllowCredentials: true,

		MaxAge: 12 * time.Hour,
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
	// 11. Initialize HTTP Server
	server := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    1 << 20, // 1 MB
	}

	// 12. Listen for Shutdown Signals
	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	// 13. Start HTTP Server
	serverErrors := make(chan error, 1)

	go func() {
		log.Printf("Server running on :%s", cfg.Port)

		if err := server.ListenAndServe(); err != nil &&
			!errors.Is(err, http.ErrServerClosed) {
			serverErrors <- err
		}
	}()

	// 14. Wait for Shutdown Signal or Server Error
	select {
	case <-ctx.Done():
		log.Println("Shutdown signal received")

	case err := <-serverErrors:
		log.Printf("HTTP server failed: %v", err)
	}

	// 15. Graceful Shutdown
	shutdownCtx, cancel := context.WithTimeout(
		context.Background(),
		10*time.Second,
	)
	defer cancel()

	log.Println("Shutting down HTTP server...")

	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Printf("Graceful shutdown failed: %v", err)

		if closeErr := server.Close(); closeErr != nil {
			log.Printf("HTTP server close failed: %v", closeErr)
		}
	}

	log.Println("HTTP server stopped")
}
