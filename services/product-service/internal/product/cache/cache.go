package cache

import (
	"context"
	"encoding/json"
	"log"
	"strconv"
	"time"

	"github.com/COPXD/product-service/infrastructure/cache/store"
	"github.com/COPXD/product-service/internal/product/domain"
	"github.com/redis/go-redis/v9"
)

const cacheTimeout = 200 * time.Millisecond

type ProductCache struct {
	store store.CacheStore
	ttl   time.Duration
}

func NewProductCache(cacheStore store.CacheStore, ttl time.Duration) *ProductCache {
	return &ProductCache{
		store: cacheStore,
		ttl:   ttl,
	}
}

func (c *ProductCache) Enabled() bool {
	return c != nil && c.store != nil && c.ttl > 0
}

func (c *ProductCache) GetVersion() (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), cacheTimeout)
	defer cancel()

	version, err := c.store.Get(ctx, CursorVersionKey)

	if err == redis.Nil {
		return "0", nil
	}

	if err != nil {
		return "", err
	}

	if _, err := strconv.ParseInt(version, 10, 64); err != nil {
		return "", err
	}

	return version, nil
}

func (c *ProductCache) GetCursor(
	version string,
	afterID uint,
	limit int,
) ([]domain.Product, bool) {
	key := CursorKey(version, afterID, limit)

	ctx, cancel := context.WithTimeout(context.Background(), cacheTimeout)
	data, err := c.store.Get(ctx, key)
	cancel()

	if err != nil {
		if err != redis.Nil {
			log.Printf("Warning: Redis cache read failed: %v", err)
		}
		return nil, false
	}

	var products []domain.Product

	if err := json.Unmarshal([]byte(data), &products); err != nil {
		log.Printf("Warning: Corrupted product cache: %v", err)
		c.deleteKey(key)
		return nil, false
	}

	return products, true
}

func (c *ProductCache) SetCursor(
	version string,
	afterID uint,
	limit int,
	products []domain.Product,
) {
	data, err := json.Marshal(products)
	if err != nil {
		log.Printf("Warning: Cache JSON encoding failed: %v", err)
		return
	}

	key := CursorKey(version, afterID, limit)

	ctx, cancel := context.WithTimeout(context.Background(), cacheTimeout)
	defer cancel()

	if err := c.store.Set(ctx, key, string(data), c.ttl); err != nil {
		log.Printf("Warning: Redis cache write failed: %v", err)
	}
}

func (c *ProductCache) GetOffset(
	version string,
	page int,
	limit int,
) ([]domain.Product, int64, bool) {
	key := OffsetKey(version, page, limit)

	ctx, cancel := context.WithTimeout(context.Background(), cacheTimeout)
	data, err := c.store.Get(ctx, key)
	cancel()

	if err != nil {
		if err != redis.Nil {
			log.Printf("Warning: Redis offset cache read failed: %v", err)
		}
		return nil, 0, false
	}

	var cached struct {
		Products []domain.Product `json:"products"`
		Total    int64            `json:"total"`
	}

	if err := json.Unmarshal([]byte(data), &cached); err != nil {
		log.Printf("Warning: Corrupted offset cache: %v", err)
		c.deleteKey(key)
		return nil, 0, false
	}

	return cached.Products, cached.Total, true
}

func (c *ProductCache) SetOffset(
	version string,
	page int,
	limit int,
	products []domain.Product,
	total int64,
) {
	cached := struct {
		Products []domain.Product `json:"products"`
		Total    int64            `json:"total"`
	}{
		Products: products,
		Total:    total,
	}

	data, err := json.Marshal(cached)
	if err != nil {
		log.Printf("Warning: Offset cache JSON encoding failed: %v", err)
		return
	}

	key := OffsetKey(version, page, limit)

	ctx, cancel := context.WithTimeout(context.Background(), cacheTimeout)
	defer cancel()

	if err := c.store.Set(ctx, key, string(data), c.ttl); err != nil {
		log.Printf("Warning: Redis offset cache write failed: %v", err)
	}
}

func (c *ProductCache) Invalidate() {
	if !c.Enabled() {
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), cacheTimeout)
	defer cancel()

	version, err := c.store.Incr(ctx, CursorVersionKey)
	if err != nil {
		log.Printf("Warning: Redis cache version increment failed: %v", err)
		return
	}

	log.Printf("[CACHE VERSION] products cursor version=%d", version)
}

func (c *ProductCache) deleteKey(key string) {
	ctx, cancel := context.WithTimeout(context.Background(), cacheTimeout)
	defer cancel()

	if err := c.store.Del(ctx, key); err != nil {
		log.Printf("Warning: Redis cache deletion failed: %v", err)
	}
}
