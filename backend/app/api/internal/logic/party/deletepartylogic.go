package party

import (
	"context"

	"apartner/app/api/internal/svc"
	"apartner/app/api/internal/types"
	"apartner/internal/db/query"

	"github.com/zeromicro/go-zero/core/logx"
)

type DeletePartyLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 删除活动
func NewDeletePartyLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DeletePartyLogic {
	return &DeletePartyLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *DeletePartyLogic) DeleteParty(req *types.DeletePartyReq) (resp *types.DeletePartyResp, err error) {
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

	if _, err := q.WithContext(l.ctx).ApParty.Delete(party); err != nil {
		return nil, &types.ErrUnavailable
	}
	return
}
