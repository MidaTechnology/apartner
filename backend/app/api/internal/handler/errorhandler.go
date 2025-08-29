package handler

import (
	"apartner/app/api/internal/types"
	"net/http"
	"os"

	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/x/errors"
)

func ErrorHandler(err error) (int, any) {
	if e, ok := err.(*errors.CodeMsg); ok {
		httpCode := http.StatusBadRequest
		switch e.Code {
		case 401:
			httpCode = http.StatusUnauthorized
		}
		return httpCode, map[string]interface{}{
			"code": e.Code,
			"msg":  e.Msg,
		}
	}

	// 对于不带 code 的错误，根据运行环境统一返回 500
	logx.Error(err.Error())
	if os.Getenv("Mode") == "dev" {
		return http.StatusInternalServerError, map[string]interface{}{
			"code": -1,
			"msg":  err.Error(),
		}
	} else {
		return http.StatusInternalServerError, map[string]interface{}{
			"code": -1,
			"msg":  types.ErrUnavailable.Msg,
		}
	}
}
