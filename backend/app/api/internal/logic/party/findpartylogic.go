package party

import (
	"context"

	"apartner/app/api/internal/svc"
	"apartner/app/api/internal/types"
	"apartner/internal/db/models"
	"apartner/internal/db/query"

	"github.com/zeromicro/go-zero/core/logx"
)

type FindPartyLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 寻找活动
func NewFindPartyLogic(ctx context.Context, svcCtx *svc.ServiceContext) *FindPartyLogic {
	return &FindPartyLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *FindPartyLogic) FindParty(req *types.FindPartyReq) (resp *types.FindPartyResp, err error) {
	uid, ok := l.ctx.Value("uid").(int64)
	if !ok || uid == 0 {
		return nil, &types.ErrUnauthorized
	}

	q := query.Use(l.svcCtx.ApartnerDB)

	// 已经参加过的活动
	party_ids := make([]int64, 0)
	err = q.WithContext(l.ctx).ApPartyParticipant.Where(q.ApPartyParticipant.UserID.Eq(uid)).Pluck(q.ApPartyParticipant.PartyID, &party_ids)
	if err != nil {
		return nil, &types.ErrUnavailable
	}

	parties, err := q.WithContext(l.ctx).ApParty.Where(
		q.ApParty.ID.NotIn(party_ids...),
		q.ApParty.OpenRecruitment.Eq(1),
	).Order(q.ApParty.ID.Desc()).Limit(200).Find()

	ps := make([]*types.Party, 0)
	for _, p := range parties {
		owner, _ := q.WithContext(l.ctx).ApUser.Where(q.ApUser.ID.Eq(p.OwnerID)).First()
		wrapped := WrapParty(p, owner)
		participants, _ := q.WithContext(l.ctx).ApPartyParticipant.Where(q.ApPartyParticipant.PartyID.Eq(p.ID)).Find()
		for _, participant := range participants {
			var user *models.ApUser
			if participant.UserID > 0 {
				user, _ = q.WithContext(l.ctx).ApUser.Where(q.ApUser.ID.Eq(participant.UserID)).First()
				participant.Name = user.Name
			}
			wrapped.Participants = append(wrapped.Participants, WrapPartyParticipant(participant, user))
		}

		consumes, _ := q.WithContext(l.ctx).ApPartyConsume.Where(q.ApPartyConsume.PartyID.Eq(p.ID)).Find()
		for _, consume := range consumes {
			wrapped.Consumes = append(wrapped.Consumes, WrapPartyConsume(consume))
		}
		ps = append(ps, wrapped)
	}

	return &types.FindPartyResp{
		Parties: ps,
	}, nil
}
