package cache

import (
	"testing"

	"github.com/COPXD/product-service/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewRedisClientNilConfig(t *testing.T) {
	client, err := NewRedisClient(nil)

	assert.Nil(t, client)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "redis config is nil")
}

func TestNewRedisClientConnectionFailed(t *testing.T) {
	cfg := &config.Config{
		RedisHost: "127.0.0.1",
		RedisPort: "1",
		RedisDB:   0,
	}

	client, err := NewRedisClient(cfg)

	assert.Nil(t, client)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "failed to connect to redis")
}
