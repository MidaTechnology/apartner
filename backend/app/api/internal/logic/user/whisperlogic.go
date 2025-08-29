package user

import (
	"context"
	"fmt"
	"mime/multipart"
	"os"
	"path/filepath"
	"time"

	"apartner/app/api/internal/svc"
	"apartner/app/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type WhisperLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 上传用户录音
func NewWhisperLogic(ctx context.Context, svcCtx *svc.ServiceContext) *WhisperLogic {
	return &WhisperLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *WhisperLogic) Whisper(files []*multipart.FileHeader) (resp *types.WhisperResp, err error) {
	uid, ok := l.ctx.Value("uid").(int64)
	if !ok || uid == 0 {
		return nil, &types.ErrUnauthorized
	}

	if len(files) == 0 {
		return nil, fmt.Errorf("没有上传文件")
	}

	// 仅处理第一个文件
	file := files[0]

	randomName := fmt.Sprintf("%d", time.Now().UnixNano())
	filename := fmt.Sprintf("user_%d_%s.%s", uid, randomName, "wav")
	savePath := fmt.Sprintf(l.svcCtx.Config.UploadPath+"/%s", filename)

	// 确保目录存在
	if err := os.MkdirAll(filepath.Dir(savePath), 0755); err != nil {
		return nil, fmt.Errorf("创建目录失败: %v", err)
	}

	dst, err := os.Create(savePath)
	if err != nil {
		return nil, fmt.Errorf("创建文件失败: %v", err)
	}
	defer dst.Close()

	// 调用 wisper 进行语义识别

	return &types.WhisperResp{
		Text: fmt.Sprintf("成功上传 %d 个文件: %v", 1, []string{file.Filename}),
	}, nil
}
