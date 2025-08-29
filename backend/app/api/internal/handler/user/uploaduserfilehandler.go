package user

import (
	"fmt"
	"mime/multipart"
	"net/http"

	"apartner/app/api/internal/logic/user"
	"apartner/app/api/internal/svc"
	"apartner/app/api/internal/types"

	"github.com/zeromicro/go-zero/rest/httpx"
	xhttp "github.com/zeromicro/x/http"
)

// 上传用户文件
func UploadUserFileHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.UploadUserFileReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		// 获取上传的文件
		err := r.ParseMultipartForm(32 << 20) // 限制上传文件大小为32MB
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		// 检查是否有MultipartForm
		if r.MultipartForm == nil {
			httpx.ErrorCtx(r.Context(), w, fmt.Errorf("无效的multipart请求"))
			return
		}

		// 尝试获取文件，支持多种字段名
		var files []*multipart.FileHeader

		// 常见的文件字段名
		fieldNames := []string{"files", "file", "upload", "image", "banner"}

		for _, fieldName := range fieldNames {
			if fileHeaders, exists := r.MultipartForm.File[fieldName]; exists && len(fileHeaders) > 0 {
				files = append(files, fileHeaders...)
			}
		}

		if len(files) == 0 {
			httpx.ErrorCtx(r.Context(), w, fmt.Errorf("没有找到上传的文件，请确保使用正确的字段名：%v", fieldNames))
			return
		}

		l := user.NewUploadUserFileLogic(r.Context(), svcCtx)
		resp, err := l.UploadUserFile(&req, files)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			xhttp.JsonBaseResponseCtx(r.Context(), w, resp)
		}
	}
}
