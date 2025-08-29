package cachex

import (
	"time"

	"github.com/zeromicro/go-zero/core/collection"
)

type MemoryCache struct {
	cache *collection.Cache
}

func NewMemoryCache(cache *collection.Cache) Cache {
	if cache == nil {
		cache, _ = collection.NewCache(time.Second * 86400)
	}
	return &MemoryCache{
		cache: cache,
	}
}

func (c *MemoryCache) Get(key string) (string, error) {
	cached, ok := c.cache.Get(key)
	if ok {
		return cached.(string), nil
	}
	return "", nil
}

func (c *MemoryCache) Set(key string, value string, expire time.Duration) error {
	c.cache.Set(key, value)
	return nil
}

func (c *MemoryCache) Del(key string) error {
	c.cache.Del(key)
	return nil
}

func (c *MemoryCache) Exists(key string) (bool, error) {
	_, ok := c.cache.Get(key)
	return ok, nil
}
