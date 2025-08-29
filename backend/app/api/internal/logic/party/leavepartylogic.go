package party

import (
	"context"
	"slices"

	"apartner/app/api/internal/svc"
	"apartner/app/api/internal/types"
	"apartner/internal/db/query"

	"github.com/zeromicro/go-zero/core/logx"
)

type LeavePartyLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 离开活动
func NewLeavePartyLogic(ctx context.Context, svcCtx *svc.ServiceContext) *LeavePartyLogic {
	return &LeavePartyLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *LeavePartyLogic) LeaveParty(req *types.LeavePartyReq) (resp *types.LeavePartyResp, err error) {

	uid, ok := l.ctx.Value("uid").(int64)
	if !ok || uid == 0 {
		return nil, &types.ErrUnauthorized
	}

	q := query.Use(l.svcCtx.ApartnerDB)

	party, err := q.WithContext(l.ctx).ApParty.Where(q.ApParty.ID.Eq(req.Id)).First()
	if err != nil {
		return nil, &types.ErrUnavailable
	}

	if party.OwnerID == uid {
		return nil, &types.ErrUnavailable
	}

	participant, err := q.WithContext(l.ctx).ApPartyParticipant.Where(q.ApPartyParticipant.PartyID.Eq(party.ID), q.ApPartyParticipant.UserID.Eq(uid)).First()
	if err != nil {
		return nil, &types.ErrUnavailable
	}

	_, err = q.WithContext(l.ctx).ApPartyParticipant.Delete(participant)
	if err != nil {
		return nil, &types.ErrUnavailable
	}

	// 清除关联的分账信息
	consumes, err := q.WithContext(l.ctx).ApPartyConsume.Where(q.ApPartyConsume.PartyID.Eq(party.ID)).Find()
	if err != nil {
		return nil, &types.ErrUnavailable
	}

	for _, consume := range consumes {
		if consume.ParticipantID == participant.ID {
			q.WithContext(l.ctx).ApPartyConsume.Delete(consume)
		} else {
			ids := consume.GetSplitParticipantIds()
			if slices.Contains(ids, participant.ID) {
				ids = slices.DeleteFunc(ids, func(id int64) bool {
					return id == participant.ID
				})
				consume.SetSplitParticipantIds(ids)
				q.WithContext(l.ctx).ApPartyConsume.Save(consume)
			}
		}
	}

	return &types.LeavePartyResp{}, nil
}
