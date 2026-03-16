package cache

import (
	"context"
	"time"

	"github.com/redis/go-redis/v9"
)

type Cache struct {
	Client *redis.Client
}

var ctx = context.Background()

func NewCache(addr string) *Cache {

	rdb := redis.NewClient(&redis.Options{
		Addr: addr,
	})

	return &Cache{
		Client: rdb,
	}
}

func (c *Cache) Get(key string) (string, error) {

	val, err := c.Client.Get(ctx, key).Result()
	return val, err
}

func (c *Cache) Set(key string, value string) error {

	return c.Client.Set(ctx, key, value, 5*time.Minute).Err()
}
