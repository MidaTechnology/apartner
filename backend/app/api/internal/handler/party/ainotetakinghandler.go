package party

import (
	"net/http"

	"apartner/app/api/internal/logic/party"
	"apartner/app/api/internal/svc"
	"apartner/app/api/internal/types"
	"github.com/zeromicro/go-zero/rest/httpx"
	xhttp "github.com/zeromicro/x/http"
)

// AI速记
func AiNoteTakingHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.AINoteReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		l := party.NewAiNoteTakingLogic(r.Context(), svcCtx)
		resp, err := l.AiNoteTaking(&req)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			xhttp.JsonBaseResponseCtx(r.Context(), w, resp)
		}
	}
}
