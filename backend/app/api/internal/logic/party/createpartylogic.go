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

type CreatePartyLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 创建活动
func NewCreatePartyLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreatePartyLogic {
	return &CreatePartyLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *CreatePartyLogic) CreateParty(req *types.CreatePartyReq) (resp *types.CreatePartyResp, err error) {
	uid, ok := l.ctx.Value("uid").(int64)
	if !ok || uid == 0 {
		return nil, &types.ErrUnauthorized
	}

	startTime := time.Unix(req.StartTime, 0)
	endTime := time.Unix(req.EndTime, 0)

	party := &models.ApParty{
		OwnerID:     uid,
		Name:        req.Name,
		Description: req.Description,
		Banner:      req.Banner,
		StartTime:   startTime,
		EndTime:     endTime,
	}

	q := query.Use(l.svcCtx.ApartnerDB)
	err = q.WithContext(l.ctx).ApParty.Save(party)

	if err != nil {
		return nil, &types.ErrUnavailable
	}

	// 添加主理人到活动
	participant := &models.ApPartyParticipant{
		PartyID: party.ID,
		UserID:  uid,
	}

	err = q.ApPartyParticipant.Save(participant)
	if err != nil {
		return nil, &types.ErrUnavailable
	}

	owner, _ := q.WithContext(l.ctx).ApUser.Where(q.ApUser.ID.Eq(party.OwnerID)).First()

	return &types.CreatePartyResp{
		Party: WrapParty(party, owner),
	}, nil
}
