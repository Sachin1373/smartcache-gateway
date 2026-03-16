package cache

import (
	"strconv"

	"github.com/redis/go-redis/v9"
)

type RedisClient struct {
	Client *redis.Client
}

func NewRedisClient(host string, port int) *RedisClient {

	addr := host + ":" + strconv.Itoa(port)

	rdb := redis.NewClient(&redis.Options{
		Addr: addr,
		DB:   0,
	})

	return &RedisClient{
		Client: rdb,
	}
}
