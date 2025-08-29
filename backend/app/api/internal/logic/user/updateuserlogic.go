package user

import (
	"context"

	"apartner/app/api/internal/svc"
	"apartner/app/api/internal/types"
	"apartner/internal/db/query"

	"github.com/zeromicro/go-zero/core/logx"
)

type UpdateUserLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 更新用户信息
func NewUpdateUserLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdateUserLogic {
	return &UpdateUserLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *UpdateUserLogic) UpdateUser(req *types.UpdateUserReq) (resp *types.UpdateUserResp, err error) {
	uid, ok := l.ctx.Value("uid").(int64)
	if !ok || uid == 0 {
		return nil, &types.ErrUnauthorized
	}

	q := query.Use(l.svcCtx.ApartnerDB)
	user, err := q.WithContext(l.ctx).ApUser.Where(q.ApUser.ID.Eq(uid)).First()
	if err != nil {
		return nil, &types.ErrForbidden
	}

	if req.Email != nil {
		user.Email = *req.Email
	}
	if req.Name != nil {
		user.Name = *req.Name
	}
	if req.Gender != nil {
		user.Gender = *req.Gender
	}
	if req.Avatar != nil {
		user.Avatar = *req.Avatar
	}
	if req.Bio != nil {
		user.Bio = *req.Bio
	}
	if req.Region != nil {
		user.Region = *req.Region
	}
	if req.Labels != nil {
		user.SetLabels(req.Labels)
	}

	err = q.WithContext(l.ctx).ApUser.Save(user)
	if err != nil {
		return nil, &types.ErrUnavailable
	}

	return &types.UpdateUserResp{
		User: WrapUser(user),
	}, nil
}
