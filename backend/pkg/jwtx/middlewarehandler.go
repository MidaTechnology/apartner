package jwtx

import (
	"context"
	"net/http"

	"github.com/zeromicro/go-zero/core/logx"
)

type ClaimKey string

func MiddlewareHandle(next http.HandlerFunc, jwtx *Jwtx) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if len(r.Header.Get("Authorization")) > 7 {
			token := r.Header.Get("Authorization")[7:]
			claims, err := jwtx.ParseToken(token)
			if err != nil {
				logx.Info(err)
				unauthorized(w)
				return
			}

			ctx := r.Context()

			for k, v := range claims {
				switch k {
				case "uid", "aid":
					if val, ok := v.(float64); ok {
						ctx = context.WithValue(ctx, ClaimKey(k), int64(val))
					} else {
						unauthorized(w)
						return
					}
				}
			}

			next.ServeHTTP(w, r.WithContext(ctx))

		} else {
			unauthorized(w)
			return
		}
	}
}

func unauthorized(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusUnauthorized)
	w.Write([]byte(`{"code":"401","msg": "Unauthorized"}`))
}
