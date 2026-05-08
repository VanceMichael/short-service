package cache

import (
	"context"
	"time"

	"github.com/redis/go-redis/v9"
)

type RedisClient struct {
	client *redis.Client
}

func NewRedisClient(addr, password string, db int) (*RedisClient, error) {
	client := redis.NewClient(&redis.Options{
		Addr:     addr,
		Password: password,
		DB:       db,
	})

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := client.Ping(ctx).Err(); err != nil {
		return nil, err
	}

	return &RedisClient{client: client}, nil
}

func (r *RedisClient) Client() *redis.Client {
	return r.client
}

func (r *RedisClient) Close() error {
	return r.client.Close()
}

func (r *RedisClient) IncrementClick(ctx context.Context, shortCode string) (int64, error) {
	key := getClickKey(shortCode)
	return r.client.Incr(ctx, key).Result()
}

func (r *RedisClient) GetClickCount(ctx context.Context, shortCode string) (int64, error) {
	key := getClickKey(shortCode)
	count, err := r.client.Get(ctx, key).Int64()
	if err == redis.Nil {
		return 0, nil
	}
	return count, err
}

func (r *RedisClient) SetClickCount(ctx context.Context, shortCode string, count int64) error {
	key := getClickKey(shortCode)
	return r.client.Set(ctx, key, count, 0).Err()
}

func (r *RedisClient) DeleteClick(ctx context.Context, shortCode string) error {
	key := getClickKey(shortCode)
	return r.client.Del(ctx, key).Err()
}

func (r *RedisClient) GetAllClickCounts(ctx context.Context) (map[string]int64, error) {
	keys, err := r.client.Keys(ctx, getClickKey("*")).Result()
	if err != nil {
		return nil, err
	}

	result := make(map[string]int64)
	for _, key := range keys {
		count, err := r.client.Get(ctx, key).Int64()
		if err != nil {
			continue
		}
		shortCode := key[len("click:"):]
		result[shortCode] = count
	}

	return result, nil
}

func getClickKey(shortCode string) string {
	return "click:" + shortCode
}
