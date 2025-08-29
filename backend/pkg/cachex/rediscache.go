package cachex

import (
	"time"

	"github.com/zeromicro/go-zero/core/stores/redis"
)

type RedisCache struct {
	redis *redis.Redis
}

func NewRedisCache(redis *redis.Redis) Cache {
	return &RedisCache{
		redis: redis,
	}
}

func (c *RedisCache) Get(key string) (string, error) {
	return c.redis.Get(key)
}

func (c *RedisCache) Set(key string, value string, expire time.Duration) error {
	return c.redis.Setex(key, value, int(expire.Seconds()))
}

func (c *RedisCache) Del(key string) error {
	_, err := c.redis.Del(key)
	return err
}

func (c *RedisCache) Exists(key string) (bool, error) {
	return c.redis.Exists(key)
}
