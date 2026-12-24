package store

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/require"
)

func newTestRedisStore(t *testing.T) (*RedisStore, *miniredis.Miniredis) {
	t.Helper()

	server := miniredis.RunT(t)
	client := redis.NewClient(&redis.Options{Addr: server.Addr()})
	t.Cleanup(func() {
		require.NoError(t, client.Close())
	})

	return NewRedisStore(client), server
}

func TestRedisStoreGet(t *testing.T) {
	store, server := newTestRedisStore(t)
	ctx := context.Background()

	server.Set("existing", "cached value")

	value, err := store.Get(ctx, "existing")
	require.NoError(t, err)
	require.Equal(t, "cached value", value)

	value, err = store.Get(ctx, "missing")
	require.Empty(t, value)
	require.ErrorIs(t, err, redis.Nil)
}

func TestRedisStoreSet(t *testing.T) {
	store, server := newTestRedisStore(t)
	ctx := context.Background()
	ttl := 2 * time.Minute

	require.NoError(t, store.Set(ctx, "product:1", "value", ttl))

	value, err := server.Get("product:1")
	require.NoError(t, err)
	require.Equal(t, "value", value)
	require.Equal(t, ttl, server.TTL("product:1"))
}

func TestRedisStoreIncr(t *testing.T) {
	store, _ := newTestRedisStore(t)
	ctx := context.Background()

	first, err := store.Incr(ctx, "products:version")
	require.NoError(t, err)
	require.EqualValues(t, 1, first)

	second, err := store.Incr(ctx, "products:version")
	require.NoError(t, err)
	require.EqualValues(t, 2, second)
}

func TestRedisStoreDel(t *testing.T) {
	store, server := newTestRedisStore(t)
	ctx := context.Background()

	server.Set("product:1", "one")
	server.Set("product:2", "two")

	require.NoError(t, store.Del(ctx, "product:1", "product:2"))
	require.False(t, server.Exists("product:1"))
	require.False(t, server.Exists("product:2"))
	require.NoError(t, store.Del(ctx))
}

func TestRedisStoreDelPatternDeletesInBatches(t *testing.T) {
	store, server := newTestRedisStore(t)

	for i := 0; i < 205; i++ {
		require.NoError(t, server.Set(fmt.Sprintf("products:%d", i), "cached"))
	}
	require.NoError(t, server.Set("other:1", "keep"))

	require.NoError(t, store.DelPattern(context.Background(), "products:*"))

	require.Len(t, server.Keys(), 1)
	require.False(t, server.Exists("products:0"))
	require.True(t, server.Exists("other:1"))
}

func TestRedisStoreReturnsRedisErrors(t *testing.T) {
	store, server := newTestRedisStore(t)
	server.Close()

	err := store.Set(context.Background(), "key", "value", time.Minute)
	require.Error(t, err)

	_, err = store.Incr(context.Background(), "counter")
	require.Error(t, err)

	err = store.Del(context.Background(), "key")
	require.Error(t, err)

	err = store.DelPattern(context.Background(), "*")
	require.Error(t, err)

	_, err = store.Get(context.Background(), "key")
	require.Error(t, err)
	require.False(t, errors.Is(err, redis.Nil))
}
