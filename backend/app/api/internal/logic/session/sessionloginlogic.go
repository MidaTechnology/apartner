package session

import (
	"context"
	"errors"
	"time"

	"apartner/app/api/internal/svc"
	"apartner/app/api/internal/types"
	"apartner/internal/db/models"
	"apartner/internal/db/query"

	"github.com/zeromicro/go-zero/core/logx"
	"gorm.io/gorm"
)

type SessionLoginLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 用户注册/登录
func NewSessionLoginLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SessionLoginLogic {
	return &SessionLoginLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *SessionLoginLogic) SessionLogin(req *types.SessionLoginReq) (resp *types.SessionLoginResp, err error) {

	// Demo 版本不验证 Verification Code

	q := query.Use(l.svcCtx.ApartnerDB)

	user, err := q.ApUser.WithContext(l.ctx).Where(q.ApUser.Email.Eq(req.Email)).First()
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			// 注册用户
			user = &models.ApUser{
				Email: req.Email,
				Name:  "dodo",
			}
			if err := q.ApUser.WithContext(l.ctx).Save(user); err != nil {
				return nil, &types.ErrUnavailable
			}
		} else {
			return nil, &types.ErrUnavailable
		}
	}

	token, err := l.svcCtx.Jwtx.SignToken("apartner", time.Now().Add(time.Hour*24*180).Unix(), map[string]interface{}{
		"uid": user.ID,
	})

	return &types.SessionLoginResp{
		AccessToken: token,
	}, nil
}
