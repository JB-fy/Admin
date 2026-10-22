package controller

import (
	"api/api"
	"api/internal/utils/upload"
	"context"

	"github.com/gogf/gf/v2/frame/g"
)

type Upload struct{}

func NewUpload() *Upload {
	return &Upload{}
}

// 获取Token
func (controllerThis *Upload) Token(ctx context.Context, req *api.UploadTokenReq) (res *api.UploadTokenRes, err error) {
	res = &api.UploadTokenRes{}
	res.TokenInfo, err = upload.NewHandler(ctx, req.Scene, 0).Token(req.Suffix)
	return
}

// 回调
func (controllerThis *Upload) Notify(ctx context.Context, req *api.UploadNotifyReq) (res *api.UploadNotifyRes, err error) {
	res = &api.UploadNotifyRes{}
	res.NotifyInfo, err = upload.NewHandler(ctx, ``, req.UploadId).Notify(g.RequestFromCtx(ctx))
	return
}
