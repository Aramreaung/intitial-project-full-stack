package config

import (
	"log"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	DBHost               string
	DBPort               string
	DBUser               string
	DBPassword           string
	DBName               string
	DBSSLMode            string
	Port                 string
	BenchmarkAutoMigrate bool

	// Database Connection Pool
	DBMaxOpenConns    int
	DBMaxIdleConns    int
	DBConnMaxLifetime int
	DBConnMaxIdleTime int

	// Redis Configuration
	RedisHost     string
	RedisPort     string
	RedisPassword string
	RedisDB       int
	RedisTTL      int

	// Cache Configuration
	CacheEnabled bool

	// Trusted Proxy Configuration
	// Supports IP addresses and CIDR ranges.
	TrustedProxies []string
}

func LoadConfig() *Config {
	if err := godotenv.Load(); err != nil {
		log.Println("Warning: .env file not found, using environment variables")
	}

	return &Config{
		DBHost:     os.Getenv("DB_HOST"),
		DBPort:     os.Getenv("DB_PORT"),
		DBUser:     os.Getenv("DB_USER"),
		DBPassword: os.Getenv("DB_PASSWORD"),
		DBName:     os.Getenv("DB_NAME"),
		DBSSLMode:  os.Getenv("DB_SSLMODE"),
		Port:       getEnv("APP_PORT", "8080"),

		// Database Connection Pool
		DBMaxOpenConns:    getEnvInt("DB_MAX_OPEN_CONNS", 25),
		DBMaxIdleConns:    getEnvInt("DB_MAX_IDLE_CONNS", 10),
		DBConnMaxLifetime: getEnvInt("DB_CONN_MAX_LIFETIME", 30),
		DBConnMaxIdleTime: getEnvInt("DB_CONN_MAX_IDLE_TIME", 5),

		// Benchmark Configuration
		BenchmarkAutoMigrate: getEnvBool("BENCHMARK_AUTO_MIGRATE", false),

		// Redis Configuration
		RedisHost:     getEnv("REDIS_HOST", "localhost"),
		RedisPort:     getEnv("REDIS_PORT", "6379"),
		RedisPassword: os.Getenv("REDIS_PASSWORD"),
		RedisDB:       getEnvIntNonNegative("REDIS_DB", 0),
		RedisTTL:      getEnvInt("REDIS_TTL", 60),

		// Cache Configuration
		CacheEnabled: getEnvBool("CACHE_ENABLED", true),

		// Trusted Proxies
		TrustedProxies: getEnvSlice("TRUSTED_PROXIES"),
	}
}

func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}

	return fallback
}

func getEnvInt(key string, fallback int) int {
	value := os.Getenv(key)

	if value == "" {
		return fallback
	}

	result, err := strconv.Atoi(value)
	if err != nil || result <= 0 {
		return fallback
	}

	return result
}

// Allows zero, which is valid for Redis database index.
func getEnvIntNonNegative(key string, fallback int) int {
	value := os.Getenv(key)

	if value == "" {
		return fallback
	}

	result, err := strconv.Atoi(value)
	if err != nil || result < 0 {
		return fallback
	}

	return result
}

func getEnvBool(key string, fallback bool) bool {
	value := os.Getenv(key)

	if value == "" {
		return fallback
	}

	result, err := strconv.ParseBool(value)
	if err != nil {
		log.Fatalf("Invalid boolean value for %s: %v", key, err)
	}

	return result
}

// Reads comma-separated IP addresses or CIDR ranges.
// Empty value returns nil, meaning no trusted proxies.
func getEnvSlice(key string) []string {
	value := strings.TrimSpace(os.Getenv(key))

	if value == "" {
		return nil
	}

	parts := strings.Split(value, ",")
	result := make([]string, 0, len(parts))

	for _, part := range parts {
		proxy := strings.TrimSpace(part)

		if proxy == "" {
			continue
		}

		result = append(result, proxy)
	}

	return result
}
