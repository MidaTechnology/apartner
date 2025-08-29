package cachex

import (
	"time"
)

type Cache interface {
	Get(key string) (string, error)
	Set(key string, value string, expire time.Duration) error
	Del(key string) error
	Exists(key string) (bool, error)
}
