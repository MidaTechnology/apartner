package party

import (
	"context"

	"apartner/app/api/internal/svc"
	"apartner/app/api/internal/types"
	"apartner/internal/db/query"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetItineraryLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 查询行程单
func NewGetItineraryLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetItineraryLogic {
	return &GetItineraryLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetItineraryLogic) GetItinerary(req *types.GetItineraryReq) (resp *types.GetItineraryResp, err error) {

	uid, ok := l.ctx.Value("uid").(int64)
	if !ok || uid == 0 {
		return nil, &types.ErrUnauthorized
	}

	q := query.Use(l.svcCtx.ApartnerDB)

	party, err := q.WithContext(l.ctx).ApParty.Where(q.ApParty.ID.Eq(req.Id)).First()
	if err != nil {
		return nil, &types.ErrUnavailable
	}

	_, err = q.WithContext(l.ctx).ApPartyParticipant.Where(q.ApPartyParticipant.PartyID.Eq(req.Id), q.ApPartyParticipant.UserID.Eq(uid)).First()
	if err != nil {
		return nil, &types.ErrUnavailable
	}

	itinerary := party.GetItinerary()

	var itineraryItems []*types.PartyItineraryItem
	for _, item := range itinerary {
		itineraryItems = append(itineraryItems, &types.PartyItineraryItem{
			Title:       item.Title,
			Description: item.Description,
			Remark:      item.Remark,
			StartTime:   item.StartTime,
			EndTime:     item.EndTime,
		})
	}

	return &types.GetItineraryResp{
		Itinerary: itineraryItems,
	}, nil
}
