package store

import (
	"context"
	"errors"
	"log"
	"time"

	"github.com/redis/go-redis/v9"
)

type RedisStore struct {
	client *redis.Client
}

func NewRedisStore(client *redis.Client) *RedisStore {
	return &RedisStore{
		client: client,
	}
}

func (s *RedisStore) Get(ctx context.Context, key string) (string, error) {
	value, err := s.client.Get(ctx, key).Result()

	switch {
	case err == nil:
		log.Printf("[CACHE HIT] key=%s", key)

	case errors.Is(err, redis.Nil):
		log.Printf("[CACHE MISS] key=%s", key)

	default:
		log.Printf("[CACHE ERROR] operation=GET key=%s error=%v", key, err)
	}

	return value, err
}

func (s *RedisStore) Set(
	ctx context.Context,
	key string,
	value string,
	ttl time.Duration,
) error {
	err := s.client.Set(ctx, key, value, ttl).Err()

	if err != nil {
		log.Printf("[CACHE ERROR] operation=SET key=%s error=%v", key, err)
		return err
	}

	log.Printf("[CACHE SET] key=%s ttl=%s", key, ttl)
	return nil
}

func (s *RedisStore) Del(ctx context.Context, keys ...string) error {
	if len(keys) == 0 {
		return nil
	}

	err := s.client.Del(ctx, keys...).Err()

	if err != nil {
		log.Printf("[CACHE ERROR] operation=DEL keys=%v error=%v", keys, err)
		return err
	}

	log.Printf("[CACHE DELETE] keys=%v", keys)
	return nil
}

func (s *RedisStore) DelPattern(ctx context.Context, pattern string) error {
	iter := s.client.Scan(ctx, 0, pattern, 100).Iterator()

	var keys []string
	var deleted int

	for iter.Next(ctx) {
		keys = append(keys, iter.Val())

		if len(keys) >= 100 {
			count := len(keys)

			if err := s.client.Del(ctx, keys...).Err(); err != nil {
				log.Printf("[CACHE ERROR] operation=DEL_PATTERN pattern=%s error=%v", pattern, err)
				return err
			}

			deleted += count
			keys = keys[:0]
		}
	}

	if err := iter.Err(); err != nil {
		log.Printf("[CACHE ERROR] operation=SCAN pattern=%s error=%v", pattern, err)
		return err
	}

	if len(keys) > 0 {
		count := len(keys)

		if err := s.client.Del(ctx, keys...).Err(); err != nil {
			log.Printf("[CACHE ERROR] operation=DEL_PATTERN pattern=%s error=%v", pattern, err)
			return err
		}

		deleted += count
	}

	log.Printf("[CACHE DELETE PATTERN] pattern=%s deleted=%d", pattern, deleted)
	return nil
}

func (s *RedisStore) Incr(ctx context.Context, key string) (int64, error) {
	value, err := s.client.Incr(ctx, key).Result()

	if err != nil {
		log.Printf("[CACHE ERROR] operation=INCR key=%s error=%v", key, err)
		return 0, err
	}

	log.Printf("[CACHE VERSION INCREMENT] key=%s version=%d", key, value)
	return value, nil
}

var _ CacheStore = (*RedisStore)(nil)
