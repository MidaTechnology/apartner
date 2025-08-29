package user

import (
	"context"
	"fmt"
	"image"
	"image/gif"
	"image/jpeg"
	"image/png"
	"mime/multipart"
	"os"
	"path/filepath"
	"time"

	"apartner/app/api/internal/svc"
	"apartner/app/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type UploadUserFileLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 上传用户文件
func NewUploadUserFileLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UploadUserFileLogic {
	return &UploadUserFileLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *UploadUserFileLogic) UploadUserFile(req *types.UploadUserFileReq, files []*multipart.FileHeader) (resp *types.UploadUserFileResp, err error) {
	uid, ok := l.ctx.Value("uid").(int64)
	if !ok || uid == 0 {
		return nil, &types.ErrUnauthorized
	}

	if len(files) == 0 {
		return nil, fmt.Errorf("没有上传文件")
	}

	var uploadedFiles []string

	// 将文件保存在 data 下
	for _, file := range files {
		// 检查文件大小 (限制为 10MB)
		if file.Size > 10*1024*1024 {
			return nil, fmt.Errorf("文件 %s 大小超过限制 (10MB)", file.Filename)
		}

		// 检查文件类型
		contentType := file.Header.Get("Content-Type")
		if !isValidImageType(contentType) {
			return nil, fmt.Errorf("文件 %s 不是有效的图片格式", file.Filename)
		}

		src, err := file.Open()
		if err != nil {
			return nil, fmt.Errorf("打开文件失败: %v", err)
		}
		defer src.Close()

		// 解码图片
		img, format, err := image.Decode(src)
		if err != nil {
			return nil, fmt.Errorf("无效的图片格式: %v", err)
		}

		// 调整图片大小
		resizedImg := resizeImage(img, 1024)

		// 生成随机文件名
		randomName := fmt.Sprintf("%d", time.Now().UnixNano())
		// 创建保存路径，使用原始格式
		filename := fmt.Sprintf("user_%d_%s.%s", uid, randomName, format)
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

		// 重新编码并保存图片
		switch format {
		case "jpeg", "jpg":
			err = jpeg.Encode(dst, resizedImg, &jpeg.Options{Quality: 90})
		case "png":
			err = png.Encode(dst, resizedImg)
		case "gif":
			err = gif.Encode(dst, resizedImg, nil)
		default:
			return nil, fmt.Errorf("不支持的图片格式: %s", format)
		}
		if err != nil {
			return nil, fmt.Errorf("保存图片失败: %v", err)
		}

		// 记录上传成功的文件路径
		uploadedFiles = append(uploadedFiles, l.svcCtx.Config.UploadUrl+"/"+filename)

		logx.Infof("用户 %d 上传文件成功: %s", uid, savePath)
	}

	return &types.UploadUserFileResp{
		URLs: uploadedFiles,
	}, nil
}

// resizeImage 调整图片大小，保持宽高比
func resizeImage(img image.Image, maxSize int) image.Image {
	bounds := img.Bounds()
	width := bounds.Dx()
	height := bounds.Dy()

	// 如果图片已经小于最大尺寸，直接返回
	if width <= maxSize && height <= maxSize {
		return img
	}

	// 计算缩放比例
	var newWidth, newHeight int
	if width > height {
		// 宽度大于高度，以宽度为准
		newWidth = maxSize
		newHeight = int(float64(height) * float64(maxSize) / float64(width))
	} else {
		// 高度大于等于宽度，以高度为准
		newHeight = maxSize
		newWidth = int(float64(width) * float64(maxSize) / float64(height))
	}

	// 确保新尺寸至少为1
	if newWidth < 1 {
		newWidth = 1
	}
	if newHeight < 1 {
		newHeight = 1
	}

	// 创建新的图片
	newImg := image.NewRGBA(image.Rect(0, 0, newWidth, newHeight))

	// 使用双线性插值进行缩放
	xRatio := float64(width) / float64(newWidth)
	yRatio := float64(height) / float64(newHeight)

	for y := 0; y < newHeight; y++ {
		for x := 0; x < newWidth; x++ {
			// 计算原图中对应的坐标
			srcX := float64(x) * xRatio
			srcY := float64(y) * yRatio

			// 获取整数部分和小数部分
			x1 := int(srcX)
			y1 := int(srcY)
			x2 := x1 + 1
			y2 := y1 + 1

			// 确保坐标在边界内
			if x1 >= width {
				x1 = width - 1
			}
			if y1 >= height {
				y1 = height - 1
			}
			if x2 >= width {
				x2 = width - 1
			}
			if y2 >= height {
				y2 = height - 1
			}

			// 简化版本：直接使用最近邻
			newImg.Set(x, y, img.At(x1, y1))
		}
	}

	return newImg
}

// isValidImageType 检查是否为有效的图片类型
func isValidImageType(contentType string) bool {
	validTypes := []string{
		"image/jpeg",
		"image/jpg",
		"image/png",
		"image/gif",
	}

	for _, validType := range validTypes {
		if contentType == validType {
			return true
		}
	}

	return false
}
