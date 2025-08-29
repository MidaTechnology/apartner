package party

import (
	"context"
	"time"

	"apartner/app/api/internal/svc"
	"apartner/app/api/internal/types"
	"apartner/internal/db/query"

	"github.com/zeromicro/go-zero/core/logx"
)

type UpdatePartyLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 更新活动
func NewUpdatePartyLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdatePartyLogic {
	return &UpdatePartyLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *UpdatePartyLogic) UpdateParty(req *types.UpdatePartyReq) (resp *types.UpdatePartyResp, err error) {

	uid, ok := l.ctx.Value("uid").(int64)
	if !ok || uid == 0 {
		return nil, &types.ErrUnauthorized
	}

	q := query.Use(l.svcCtx.ApartnerDB)

	user, err := q.WithContext(l.ctx).ApUser.Where(q.ApUser.ID.Eq(uid)).First()
	if err != nil {
		return nil, &types.ErrUnavailable
	}

	party, err := q.WithContext(l.ctx).ApParty.Where(q.ApParty.ID.Eq(req.Id)).First()
	if err != nil {
		return nil, &types.ErrUnavailable
	}

	if party.OwnerID != uid {
		return nil, &types.ErrForbidden
	}

	if req.Name != nil {
		party.Name = *req.Name
	}
	if req.Description != nil {
		party.Description = *req.Description
	}
	if req.Banner != nil {
		party.Banner = *req.Banner
	}
	if req.StartTime != nil {
		party.StartTime = time.Unix(*req.StartTime, 0)
	}
	if req.EndTime != nil {
		party.EndTime = time.Unix(*req.EndTime, 0)
	}
	if req.Notification != nil {
		party.Notification = *req.Notification
	}
	if req.OpenRecruitment != nil {
		if *req.OpenRecruitment {
			party.OpenRecruitment = 1
		} else {
			party.OpenRecruitment = 0
		}
	}

	if err := q.WithContext(l.ctx).ApParty.Save(party); err != nil {
		return nil, &types.ErrUnavailable
	}

	resp = &types.UpdatePartyResp{
		Party: WrapParty(party, user),
	}

	return
}
