package jwtx

import "context"

func GetUid(ctx context.Context) (uid int64, ok bool) {
	uid, ok = ctx.Value(ClaimKey("uid")).(int64)
	return
}

func GetAid(ctx context.Context) (aid int64, ok bool) {
	aid, ok = ctx.Value(ClaimKey("aid")).(int64)
	return
}
