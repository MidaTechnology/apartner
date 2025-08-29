package middleware

import (
	jwt "apartner/pkg/jwtx"
	"context"
	"net/http"

	"github.com/zeromicro/go-zero/core/logx"
)

type AuthMiddleware struct {
	jwtx *jwt.Jwtx
}

func NewAuthMiddleware(jwtx *jwt.Jwtx) *AuthMiddleware {
	return &AuthMiddleware{
		jwtx: jwtx,
	}
}

func (m *AuthMiddleware) Handle(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		ctx := r.Context()

		// 根据 Authorization 认证头判断认证类型
		authorization := r.Header.Get("Authorization")
		if authorization != "" {
			// Authentication 认证
			// 认证类型
			if authorization[:7] == "Bearer " {
				// Bearer - jwt 认证
				token := r.Header.Get("Authorization")[7:]
				claims, err := m.jwtx.ParseToken(token)
				if err != nil {
					logx.Error(err)
					m.unauthorized(w)
					return
				}
				for k, v := range claims {
					switch k {
					case "uid":
						if val, ok := v.(float64); ok {
							ctx = context.WithValue(ctx, k, int64(val))
						} else {
							logx.Error("uid type assertion to float64 failed: %v", v)
							m.unauthorized(w)
							return
						}
					}
				}

			} else {
				// 不支持的认证类型
				m.unauthorized(w)
				return
			}

		} else {
			// 目前仅支持 Authorization 认证, Cookie 认证待实现
			m.unauthorized(w)
			return
		}

		// 认证通过，继续处理请求
		next.ServeHTTP(w, r.WithContext(ctx))
	}
}

func (m *AuthMiddleware) unauthorized(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusUnauthorized)
	w.Write([]byte(`{"code":"401","msg": "Unauthorized"}`))
}
