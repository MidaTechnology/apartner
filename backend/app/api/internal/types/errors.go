package types

import (
	err "github.com/zeromicro/x/errors"
)

var (
	// 通用类业务错误
	ErrInvalidReq   = err.CodeMsg{Code: 400, Msg: "Invalid request"}
	ErrTooManyReq   = err.CodeMsg{Code: 429, Msg: "Too many requests"}
	ErrUnauthorized = err.CodeMsg{Code: 401, Msg: "Unauthorized"}
	ErrForbidden    = err.CodeMsg{Code: 403, Msg: "Forbidden"}
	ErrUnavailable  = err.CodeMsg{Code: 503, Msg: "Service temporarily unavailable"}
)
