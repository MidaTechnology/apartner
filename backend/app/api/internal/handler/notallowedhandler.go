package handler

import (
	"apartner/app/api/internal/svc"
	"net/http"

	"github.com/zeromicro/go-zero/rest/httpx"
)

func NotAllowedHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		httpx.WriteJson(w, 405, struct {
			Code    int    `json:"code"`
			Message string `json:"msg"`
		}{
			Code:    405,
			Message: "method not allowed",
		})
	}
}
