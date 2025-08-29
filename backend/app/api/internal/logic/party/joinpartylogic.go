package party

import (
	"context"
	"errors"

	"apartner/app/api/internal/svc"
	"apartner/app/api/internal/types"
	"apartner/internal/db/models"
	"apartner/internal/db/query"

	"github.com/zeromicro/go-zero/core/logx"
	"gorm.io/gorm"
)

type JoinPartyLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 加入活动
func NewJoinPartyLogic(ctx context.Context, svcCtx *svc.ServiceContext) *JoinPartyLogic {
	return &JoinPartyLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *JoinPartyLogic) JoinParty(req *types.JoinPartyReq) (resp *types.JoinPartyResp, err error) {

	uid, ok := l.ctx.Value("uid").(int64)
	if !ok || uid == 0 {
		return nil, &types.ErrUnauthorized
	}

	q := query.Use(l.svcCtx.ApartnerDB)

	party, err := q.WithContext(l.ctx).ApParty.Where(q.ApParty.ID.Eq(req.Id)).First()
	if err != nil {
		return nil, &types.ErrUnavailable
	}

	participant, err := q.WithContext(l.ctx).ApPartyParticipant.Where(q.ApPartyParticipant.PartyID.Eq(party.ID), q.ApPartyParticipant.UserID.Eq(uid)).First()
	if err != nil {
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, &types.ErrUnavailable
		}
		participant = &models.ApPartyParticipant{
			PartyID: party.ID,
			UserID:  uid,
		}
		err = q.ApPartyParticipant.Save(participant)
		if err != nil {
			return nil, &types.ErrUnavailable
		}
	}

	return &types.JoinPartyResp{}, nil
}
