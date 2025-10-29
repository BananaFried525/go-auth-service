package redis

import (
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
	panic("unimplemented")
}
