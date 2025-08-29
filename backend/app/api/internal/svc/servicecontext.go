package svc

import (
	"apartner/app/api/internal/config"
	"apartner/app/api/internal/middleware"
	"apartner/pkg/cachex"
	"apartner/pkg/gormx"
	"apartner/pkg/jwtx"

	"github.com/tmc/langchaingo/llms/openai"
	"github.com/zeromicro/go-zero/core/stores/redis"
	"github.com/zeromicro/go-zero/rest"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

type ServiceContext struct {
	Config config.Config

	Jwtx *jwtx.Jwtx

	ApartnerDB *gorm.DB

	AuthMiddleware rest.Middleware

	LLM *openai.LLM
}

func NewServiceContext(c config.Config) *ServiceContext {

	rds := redis.MustNewRedis(c.Redis)
	cache := cachex.NewRedisCache(rds)
	jwtx := jwtx.NewJwtx(c.Jwtx, cache)

	apartnerDB, err := gorm.Open(mysql.Open(c.Database.Apartner.DSN), &gorm.Config{Logger: gormx.NewGormLogger(c.Mode)})
	if err != nil {
		panic(err)
	}

	llm, err := openai.New(
		openai.WithBaseURL("https://openrouter.ai/api/v1"),
		openai.WithModel(c.OpenRouterModel),
		openai.WithToken(c.OpenRouterToken),
	)

	return &ServiceContext{
		Config: c,

		Jwtx: jwtx,

		ApartnerDB: apartnerDB,

		AuthMiddleware: middleware.NewAuthMiddleware(jwtx).Handle,

		LLM: llm,
	}
}
