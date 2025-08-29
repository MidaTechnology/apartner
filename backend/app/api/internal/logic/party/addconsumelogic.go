package party

import (
	"context"
	"time"

	"apartner/app/api/internal/svc"
	"apartner/app/api/internal/types"
	"apartner/internal/db/models"
	"apartner/internal/db/query"

	"github.com/zeromicro/go-zero/core/logx"
)

type AddConsumeLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 添加记账信息
func NewAddConsumeLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AddConsumeLogic {
	return &AddConsumeLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *AddConsumeLogic) AddConsume(req *types.AddConsumeReq) (resp *types.AddConsumeResp, err error) {
	uid, ok := l.ctx.Value("uid").(int64)
	if !ok || uid == 0 {
		return nil, &types.ErrUnauthorized
	}

	q := query.Use(l.svcCtx.ApartnerDB)

	participant, err := q.WithContext(l.ctx).ApPartyParticipant.Where(q.ApPartyParticipant.PartyID.Eq(req.Id), q.ApPartyParticipant.UserID.Eq(uid)).First()
	if err != nil {
		return nil, &types.ErrUnavailable
	}

	if req.Amount <= 0 {
		return nil, &types.ErrForbidden
	}

	consume := &models.ApPartyConsume{
		PartyID:       req.Id,
		ParticipantID: participant.ID,
		ConsumeType:   req.ConsumeType,
		Title:         req.Title,
		Amount:        req.Amount,
		Remark:        req.Remark,
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}

	if req.SplitParticipantIds != nil && len(req.SplitParticipantIds) > 0 {
		consume.SetSplitParticipantIds(req.SplitParticipantIds)
	}

	if err := q.WithContext(l.ctx).ApPartyConsume.Save(consume); err != nil {
		return nil, &types.ErrUnavailable
	}

	return
}
