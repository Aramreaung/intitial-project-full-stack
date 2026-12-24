package config

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestLoadConfigDefaultsAndEnvironment(t *testing.T) {
	t.Chdir(t.TempDir())

	for _, key := range []string{
		"DB_HOST",
		"DB_PORT",
		"DB_USER",
		"DB_PASSWORD",
		"DB_NAME",
		"DB_SSLMODE",
		"APP_PORT",
		"DB_MAX_OPEN_CONNS",
		"DB_MAX_IDLE_CONNS",
		"DB_CONN_MAX_LIFETIME",
		"DB_CONN_MAX_IDLE_TIME",
		"REDIS_HOST",
		"REDIS_PORT",
		"REDIS_PASSWORD",
		"REDIS_DB",
		"REDIS_TTL",
		"CACHE_ENABLED",
	} {
		t.Setenv(key, "")
	}

	// Default configuration
	defaults := LoadConfig()

	assert.Equal(t, &Config{
		Port:              "8080",
		DBMaxOpenConns:    25,
		DBMaxIdleConns:    10,
		DBConnMaxLifetime: 30,
		DBConnMaxIdleTime: 5,
		RedisHost:         "localhost",
		RedisPort:         "6379",
		RedisPassword:     "",
		RedisDB:           0,
		RedisTTL:          60,
		CacheEnabled:      true,
	}, defaults)

	// Database environment
	t.Setenv("DB_HOST", "db")
	t.Setenv("DB_PORT", "5432")
	t.Setenv("DB_USER", "test-user")
	t.Setenv("DB_PASSWORD", "test-password")
	t.Setenv("DB_NAME", "test-db")
	t.Setenv("DB_SSLMODE", "disable")
	t.Setenv("APP_PORT", "9090")
	t.Setenv("DB_MAX_OPEN_CONNS", "40")
	t.Setenv("DB_MAX_IDLE_CONNS", "20")
	t.Setenv("DB_CONN_MAX_LIFETIME", "60")
	t.Setenv("DB_CONN_MAX_IDLE_TIME", "15")

	// Redis environment
	t.Setenv("REDIS_HOST", "redis")
	t.Setenv("REDIS_PORT", "6380")
	t.Setenv("REDIS_PASSWORD", "test-redis-password")
	t.Setenv("REDIS_DB", "2")
	t.Setenv("REDIS_TTL", "120")

	config := LoadConfig()

	assert.Equal(t, &Config{
		DBHost:            "db",
		DBPort:            "5432",
		DBUser:            "test-user",
		DBPassword:        "test-password",
		DBName:            "test-db",
		DBSSLMode:         "disable",
		Port:              "9090",
		DBMaxOpenConns:    40,
		DBMaxIdleConns:    20,
		DBConnMaxLifetime: 60,
		DBConnMaxIdleTime: 15,
		RedisHost:         "redis",
		RedisPort:         "6380",
		RedisPassword:     "test-redis-password",
		RedisDB:           2,
		RedisTTL:          120,
		CacheEnabled:      true,
	}, config)
}

func TestGetEnv(t *testing.T) {
	t.Setenv("TEST_CONFIG_VALUE", "configured")
	assert.Equal(t, "configured", getEnv("TEST_CONFIG_VALUE", "fallback"))

	t.Setenv("TEST_CONFIG_VALUE", "")
	assert.Equal(t, "fallback", getEnv("TEST_CONFIG_VALUE", "fallback"))
}

func TestGetEnvInt(t *testing.T) {
	tests := []struct {
		name     string
		value    string
		fallback int
		expected int
	}{
		{name: "configured", value: "12", fallback: 5, expected: 12},
		{name: "empty", value: "", fallback: 5, expected: 5},
		{name: "not an integer", value: "invalid", fallback: 5, expected: 5},
		{name: "whitespace", value: " 12", fallback: 5, expected: 5},
		{
			name:     "integer overflow",
			value:    "999999999999999999999999999999999999999",
			fallback: 5,
			expected: 5,
		},
		{name: "zero", value: "0", fallback: 5, expected: 5},
		{name: "negative", value: "-1", fallback: 5, expected: 5},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Setenv("TEST_CONFIG_INT", test.value)
			assert.Equal(t, test.expected, getEnvInt("TEST_CONFIG_INT", test.fallback))
		})
	}
}
func TestLoadConfigCacheEnabled(t *testing.T) {
	t.Setenv("CACHE_ENABLED", "true")

	cfg := LoadConfig()

	assert.True(t, cfg.CacheEnabled)
}

func TestLoadConfigCacheDisabled(t *testing.T) {
	t.Setenv("CACHE_ENABLED", "false")

	cfg := LoadConfig()

	assert.False(t, cfg.CacheEnabled)
}

func TestLoadConfigTrustedProxies(t *testing.T) {
	t.Setenv("TRUSTED_PROXIES", "172.18.0.5, 172.18.0.6")

	cfg := LoadConfig()

	assert.Equal(t, []string{
		"172.18.0.5",
		"172.18.0.6",
	}, cfg.TrustedProxies)
}

func TestLoadConfigTrustedProxiesEmpty(t *testing.T) {
	t.Setenv("TRUSTED_PROXIES", "")

	cfg := LoadConfig()

	assert.Nil(t, cfg.TrustedProxies)
}

func TestGetEnvSlice(t *testing.T) {
	tests := []struct {
		name     string
		value    string
		expected []string
	}{
		{
			name:     "empty value",
			value:    "",
			expected: nil,
		},
		{
			name:     "single IP",
			value:    "127.0.0.1",
			expected: []string{"127.0.0.1"},
		},
		{
			name:     "multiple IPs",
			value:    "127.0.0.1,192.168.1.10",
			expected: []string{"127.0.0.1", "192.168.1.10"},
		},
		{
			name:     "CIDR range",
			value:    "10.0.0.0/24",
			expected: []string{"10.0.0.0/24"},
		},
		{
			name:     "trim whitespace",
			value:    " 127.0.0.1 , 10.0.0.0/24 ",
			expected: []string{"127.0.0.1", "10.0.0.0/24"},
		},
		{
			name:     "ignore empty entries",
			value:    "127.0.0.1,,  ,192.168.1.10",
			expected: []string{"127.0.0.1", "192.168.1.10"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("TRUSTED_PROXIES", tt.value)

			result := getEnvSlice("TRUSTED_PROXIES")

			assert.Equal(t, tt.expected, result)
		})
	}
}
