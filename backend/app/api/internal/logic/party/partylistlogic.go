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

type PartyListLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 活动列表
func NewPartyListLogic(ctx context.Context, svcCtx *svc.ServiceContext) *PartyListLogic {
	return &PartyListLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *PartyListLogic) PartyList(req *types.PartyListReq) (resp *types.PartyListResp, err error) {
	uid, ok := l.ctx.Value("uid").(int64)
	if !ok || uid == 0 {
		return nil, &types.ErrUnauthorized
	}

	q := query.Use(l.svcCtx.ApartnerDB)

	partyIds := make([]int64, 0)
	err = q.WithContext(l.ctx).ApPartyParticipant.Where(q.ApPartyParticipant.UserID.Eq(uid)).Pluck(q.ApPartyParticipant.PartyID, &partyIds)
	if err != nil {
		return nil, &types.ErrUnavailable
	}

	parties, err := q.WithContext(l.ctx).ApParty.Where(q.ApParty.ID.In(partyIds...)).Order(q.ApParty.ID.Desc()).Find()
	if err != nil {
		return nil, &types.ErrUnavailable
	}

	ps := make([]*types.Party, 0)
	for _, p := range parties {
		owner, _ := q.WithContext(l.ctx).ApUser.Where(q.ApUser.ID.Eq(p.OwnerID)).First()
		wrapped := WrapParty(p, owner)
		wrapped.ConsumeUserTotals = make(map[int64]float64, 0)
		wrapped.ConsumeUserDeduct = make(map[int64]float64, 0)
		participants, _ := q.WithContext(l.ctx).ApPartyParticipant.Where(q.ApPartyParticipant.PartyID.Eq(p.ID)).Find()
		for _, participant := range participants {
			var user *models.ApUser
			if participant.UserID > 0 {
				user, _ = q.WithContext(l.ctx).ApUser.Where(q.ApUser.ID.Eq(participant.UserID)).First()
				participant.Name = user.Name
				participant.Avatar = user.Avatar
			}
			wrapped.Participants = append(wrapped.Participants, WrapPartyParticipant(participant, user))
			wrapped.ConsumeUserTotals[participant.ID] = 0
			wrapped.ConsumeUserDeduct[participant.ID] = 0
		}

		consumes, _ := q.WithContext(l.ctx).ApPartyConsume.Where(q.ApPartyConsume.PartyID.Eq(p.ID)).Order(q.ApPartyConsume.ID.Desc()).Find()
		for _, consume := range consumes {
			wrapped.ConsumeTotal += consume.Amount
			splits := consume.GetSplitParticipantIds()
			if len(splits) > 0 {
				// 有分账信息
				a := consume.Amount / float64(len(splits))
				for _, participant := range wrapped.Participants {
					if slices.Contains(splits, participant.Id) {
						wrapped.ConsumeUserTotals[participant.Id] += a
						wrapped.ConsumeUserDeduct[participant.Id] += a
					}
				}
			} else {
				// 所有人分账
				a := consume.Amount / float64(len(wrapped.Participants))
				for _, participant := range wrapped.Participants {
					wrapped.ConsumeUserTotals[participant.Id] += a
					wrapped.ConsumeUserDeduct[participant.Id] += a
				}
			}
			wrapped.ConsumeUserDeduct[consume.ParticipantID] -= consume.Amount
			wrapped.Consumes = append(wrapped.Consumes, WrapPartyConsume(consume))
		}
		ps = append(ps, wrapped)
	}

	resp = &types.PartyListResp{
		Parties: ps,
	}
	return
}
