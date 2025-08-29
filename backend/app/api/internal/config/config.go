package config

import (
	"apartner/pkg/jwtx"

	"github.com/zeromicro/go-zero/core/stores/redis"
	"github.com/zeromicro/go-zero/rest"
)

type Config struct {
	rest.RestConf

	Redis redis.RedisConf

	Jwtx jwtx.JwtConf

	Database struct {
		Apartner struct {
			DSN string
		}
	}

	UploadPath string
	UploadUrl  string

	WisperApi string

	OpenRouterModel string
	OpenRouterToken string
}
