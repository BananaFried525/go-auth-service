package redis

import (
	"context"

	"github.com/go_auth_service/src/internal/repository"
	"github.com/redis/go-redis/v9"
)

type CacheRepository struct {
	client *redis.Client
}

func NewRedisRepository(client *redis.Client) repository.CacheRepository {
	return &CacheRepository{
		client: client,
	}
}

func (c *CacheRepository) Delete(key string) error {
	panic("unimplemented")
}

func (c *CacheRepository) Get(key string) (string, error) {
	panic("unimplemented")
}

func (c *CacheRepository) Set(key string, value string) error {
	ctx := context.Background()
	_, err := c.client.HSet(ctx, key, "data", value).Result()
	if err != nil {
		return err
	}

	return nil
}
