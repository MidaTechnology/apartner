package party

import (
	"context"

	"apartner/app/api/internal/svc"
	"apartner/app/api/internal/types"
	"apartner/internal/db/query"

	"github.com/zeromicro/go-zero/core/logx"
)

type AddImageLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 添加图片
func NewAddImageLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AddImageLogic {
	return &AddImageLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *AddImageLogic) AddImage(req *types.AddImageReq) (resp *types.AddImageResp, err error) {
	uid, ok := l.ctx.Value("uid").(int64)
	if !ok || uid == 0 {
		return nil, &types.ErrUnauthorized
	}

	q := query.Use(l.svcCtx.ApartnerDB)

	_, err = q.WithContext(l.ctx).ApPartyParticipant.Where(q.ApPartyParticipant.PartyID.Eq(req.Id), q.ApPartyParticipant.UserID.Eq(uid)).First()
	if err != nil {
		return nil, &types.ErrUnavailable
	}

	// 添加图片
	party, err := q.WithContext(l.ctx).ApParty.Where(q.ApParty.ID.Eq(req.Id)).First()
	if err != nil {
		return nil, &types.ErrUnavailable
	}

	images := party.GetImages()
	images = append(images, req.Image)
	party.SetImages(images)

	err = q.WithContext(l.ctx).ApParty.Save(party)
	if err != nil {
		return nil, &types.ErrUnavailable
	}

	return &types.AddImageResp{
		Image: req.Image,
	}, nil
}
