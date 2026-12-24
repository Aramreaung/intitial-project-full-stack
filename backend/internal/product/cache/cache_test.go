
package cache

import (
	"testing"
	"time"

	"github.com/COPXD/golang-postgres/infrastructure/cache/store"
	"github.com/COPXD/golang-postgres/internal/product/domain"
	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/require"
)

func newTestProductCache(t *testing.T) (*ProductCache, *miniredis.Miniredis) {
	t.Helper()

	server := miniredis.RunT(t)
	client := redis.NewClient(&redis.Options{Addr: server.Addr()})

	t.Cleanup(func() {
		require.NoError(t, client.Close())
	})

	return NewProductCache(store.NewRedisStore(client), time.Minute), server
}

func TestProductCacheCursorRoundTripAndInvalidation(t *testing.T) {
	productCache, _ := newTestProductCache(t)

	version, err := productCache.GetVersion()
	require.NoError(t, err)
	require.Equal(t, "0", version)

	products := []domain.Product{{ID: 1, Name: "Coffee"}}
	productCache.SetCursor(version, 0, 10, products)

	cachedProducts, found := productCache.GetCursor(version, 0, 10)
	require.True(t, found)
	require.Equal(t, products, cachedProducts)

	productCache.Invalidate()
	version, err = productCache.GetVersion()
	require.NoError(t, err)
	require.Equal(t, "1", version)

	_, found = productCache.GetCursor(version, 0, 10)
	require.False(t, found)
}

func TestProductCacheOffsetRoundTrip(t *testing.T) {
	productCache, _ := newTestProductCache(t)

	version, err := productCache.GetVersion()
	require.NoError(t, err)

	products := []domain.Product{
		{ID: 1, Name: "Coffee", Price: 150},
		{ID: 2, Name: "Tea", Price: 100},
	}
	const total int64 = 100000

	productCache.SetOffset(version, 1, 10, products, total)

	cachedProducts, cachedTotal, found :=
		productCache.GetOffset(version, 1, 10)

	require.True(t, found)
	require.Equal(t, products, cachedProducts)
	require.Equal(t, total, cachedTotal)
}

func TestProductCacheOffsetMiss(t *testing.T) {
	productCache, _ := newTestProductCache(t)

	products, total, found := productCache.GetOffset("0", 1, 10)

	require.False(t, found)
	require.Nil(t, products)
	require.Zero(t, total)
}

func TestProductCacheOffsetInvalidation(t *testing.T) {
	productCache, _ := newTestProductCache(t)

	version, err := productCache.GetVersion()
	require.NoError(t, err)

	products := []domain.Product{{ID: 1, Name: "Coffee"}}
	productCache.SetOffset(version, 1, 10, products, 100)

	productCache.Invalidate()

	newVersion, err := productCache.GetVersion()
	require.NoError(t, err)
	require.NotEqual(t, version, newVersion)

	_, _, found := productCache.GetOffset(newVersion, 1, 10)
	require.False(t, found)
}

func TestProductCacheOffsetExpiration(t *testing.T) {
	productCache, server := newTestProductCache(t)

	products := []domain.Product{{ID: 1, Name: "Coffee"}}
	productCache.SetOffset("0", 1, 10, products, 100)

	server.FastForward(2 * time.Minute)

	_, _, found := productCache.GetOffset("0", 1, 10)
	require.False(t, found)
}
