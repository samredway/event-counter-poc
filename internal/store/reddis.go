package store

import (
	"context"

	redis "github.com/redis/go-redis/v9"
)

type RedisStore struct {
	client *redis.Client
}

func NewRedisStore() *RedisStore {
	rdb := redis.NewClient(&redis.Options{
		Addr:     "localhost:6379",
		Password: "", // no password set
		DB:       0,  // use default DB
	})
	return &RedisStore{client: rdb}
}

func (rs *RedisStore) IncrementCount(ctx context.Context, userID string) (int, error) {
	count, err := rs.client.Incr(ctx, "usage:"+userID).Result()
	return int(count), err
}

func (rs *RedisStore) GetCount(ctx context.Context, userID string) (int, error) {
	count, err := rs.client.Get(ctx, "usage:"+userID).Int64()
	return int(count), err
}

func (rs *RedisStore) Close() error {
	return rs.client.Close()
}
