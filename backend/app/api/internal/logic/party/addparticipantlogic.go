package party

import (
	"context"

	"apartner/app/api/internal/svc"
	"apartner/app/api/internal/types"
	"apartner/internal/db/models"
	"apartner/internal/db/query"

	"github.com/zeromicro/go-zero/core/logx"
)

type AddParticipantLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 添加(虚拟)参与者
func NewAddParticipantLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AddParticipantLogic {
	return &AddParticipantLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *AddParticipantLogic) AddParticipant(req *types.AddParticipantReq) (resp *types.AddParticipantResp, err error) {
	uid, ok := l.ctx.Value("uid").(int64)
	if !ok || uid == 0 {
		return nil, &types.ErrUnauthorized
	}

	q := query.Use(l.svcCtx.ApartnerDB)

	party, err := q.WithContext(l.ctx).ApParty.Where(q.ApParty.ID.Eq(req.Id)).First()
	if err != nil {
		return nil, &types.ErrUnavailable
	}

	if party.OwnerID != uid {
		return nil, &types.ErrForbidden
	}

	participant := &models.ApPartyParticipant{
		PartyID: party.ID,
		Name:    req.Name,
		UserID:  0,
	}

	if err := q.WithContext(l.ctx).ApPartyParticipant.Save(participant); err != nil {
		return nil, &types.ErrUnavailable
	}

	return &types.AddParticipantResp{
		Participant: WrapPartyParticipant(participant, nil),
	}, nil
}
