package handler

import (
	"apartner/app/api/internal/svc"
	"net/http"

	"github.com/zeromicro/go-zero/rest/httpx"
)

func NotFoundHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		httpx.WriteJson(w, 404, struct {
			Code    int    `json:"code"`
			Message string `json:"msg"`
		}{
			Code:    404,
			Message: "not found",
		})
	}
}
