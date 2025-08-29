package party

import (
	"context"

	"apartner/app/api/internal/svc"
	"apartner/app/api/internal/types"
	"apartner/internal/db/query"

	"github.com/zeromicro/go-zero/core/logx"
)

type RemoveConsumeLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 删除记账信息
func NewRemoveConsumeLogic(ctx context.Context, svcCtx *svc.ServiceContext) *RemoveConsumeLogic {
	return &RemoveConsumeLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *RemoveConsumeLogic) RemoveConsume(req *types.RemoveConsumeReq) (resp *types.RemoveConsumeResp, err error) {

	uid, ok := l.ctx.Value("uid").(int64)
	if !ok || uid == 0 {
		return nil, &types.ErrUnauthorized
	}

	q := query.Use(l.svcCtx.ApartnerDB)

	party, err := q.WithContext(l.ctx).ApParty.Where(q.ApParty.ID.Eq(req.Id)).First()
	if err != nil {
		return nil, &types.ErrUnavailable
	}

	consume, err := q.WithContext(l.ctx).ApPartyConsume.Where(q.ApPartyConsume.ID.Eq(req.ConsumeId)).First()
	if err != nil {
		return nil, &types.ErrUnavailable
	}

	// 仅主理人和添加者可以删除
	participant, err := q.WithContext(l.ctx).ApPartyParticipant.Where(q.ApPartyParticipant.PartyID.Eq(req.Id), q.ApPartyParticipant.UserID.Eq(uid)).First()
	if err != nil {
		return nil, &types.ErrUnavailable
	}
	if party.OwnerID != uid && consume.ParticipantID != participant.ID {
		return nil, &types.ErrForbidden
	}

	_, err = q.WithContext(l.ctx).ApPartyConsume.Delete(consume)
	if err != nil {
		return nil, &types.ErrUnavailable
	}

	return
}
