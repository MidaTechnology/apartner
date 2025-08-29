package party

import (
	"context"
	"slices"

	"apartner/app/api/internal/svc"
	"apartner/app/api/internal/types"
	"apartner/internal/db/models"
	"apartner/internal/db/query"

	"github.com/zeromicro/go-zero/core/logx"
)

type PartyLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 活动信息
func NewPartyLogic(ctx context.Context, svcCtx *svc.ServiceContext) *PartyLogic {
	return &PartyLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *PartyLogic) Party(req *types.PartyReq) (resp *types.PartyResp, err error) {

	uid, ok := l.ctx.Value("uid").(int64)
	if !ok || uid == 0 {
		return nil, &types.ErrUnauthorized
	}

	q := query.Use(l.svcCtx.ApartnerDB)

	party, err := q.WithContext(l.ctx).ApParty.Where(q.ApParty.ID.Eq(req.Id)).First()
	if err != nil {
		return nil, &types.ErrUnavailable
	}

	owner, _ := q.WithContext(l.ctx).ApUser.Where(q.ApUser.ID.Eq(party.OwnerID)).First()
	participants, _ := q.WithContext(l.ctx).ApPartyParticipant.Where(q.ApPartyParticipant.PartyID.Eq(party.ID)).Find()
	consumes, _ := q.WithContext(l.ctx).ApPartyConsume.Where(q.ApPartyConsume.PartyID.Eq(party.ID)).Order(q.ApPartyConsume.ID.Desc()).Find()

	p := WrapParty(party, owner)
	p.ConsumeUserTotals = make(map[int64]float64, 0)
	p.ConsumeUserDeduct = make(map[int64]float64, 0)
	for _, participant := range participants {
		var user *models.ApUser
		if participant.UserID > 0 {
			user, _ = q.WithContext(l.ctx).ApUser.Where(q.ApUser.ID.Eq(participant.UserID)).First()
			if user != nil {
				participant.Name = user.Name
				participant.Avatar = user.Avatar
			}
		}
		p.Participants = append(p.Participants, WrapPartyParticipant(participant, user))
		p.ConsumeUserTotals[participant.ID] = 0
		p.ConsumeUserDeduct[participant.ID] = 0
	}

	for _, consume := range consumes {
		p.ConsumeTotal += consume.Amount
		splits := consume.GetSplitParticipantIds()
		if len(splits) > 0 {
			// 有分账信息
			a := consume.Amount / float64(len(splits))
			for _, participant := range p.Participants {
				if slices.Contains(splits, participant.Id) {
					p.ConsumeUserTotals[participant.Id] += a
					p.ConsumeUserDeduct[participant.Id] += a
				}
			}
		} else {
			// 所有人分账
			a := consume.Amount / float64(len(p.Participants))
			for _, participant := range p.Participants {
				p.ConsumeUserTotals[participant.Id] += a
				p.ConsumeUserDeduct[participant.Id] += a
			}
		}
		p.ConsumeUserDeduct[consume.ParticipantID] -= consume.Amount
		p.Consumes = append(p.Consumes, WrapPartyConsume(consume))
	}

	resp = &types.PartyResp{
		Party: p,
	}
	return
}
