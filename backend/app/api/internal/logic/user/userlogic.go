package user

import (
	"context"

	"apartner/app/api/internal/svc"
	"apartner/app/api/internal/types"
	"apartner/internal/db/query"

	"github.com/zeromicro/go-zero/core/logx"
)

type UserLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 用户信息
func NewUserLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UserLogic {
	return &UserLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *UserLogic) User(req *types.UserReq) (resp *types.UserResp, err error) {
	uid, ok := l.ctx.Value("uid").(int64)
	if !ok || uid == 0 {
		return nil, &types.ErrUnauthorized
	}

	if req.ID <= 0 {
		req.ID = uid
	}

	q := query.Use(l.svcCtx.ApartnerDB)

	user, err := q.WithContext(l.ctx).ApUser.Where(q.ApUser.ID.Eq(req.ID)).First()
	if err != nil {
		return nil, &types.ErrUnavailable
	}

	return &types.UserResp{
		User: WrapUser(user),
	}, nil
}
