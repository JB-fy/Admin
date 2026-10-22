package upload

import (
	daoUpload "api/internal/dao/upload"
	"api/internal/utils"
	"api/internal/utils/upload/model"
	"context"
	"net/url"
	"path/filepath"

	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/util/gconv"
)

type Handler struct {
	Ctx      context.Context
	Scene    string //上传场景。default默认。根据自身需求扩展，用于确定上传通道和上传参数
	UploadId uint   //上传ID
	upload   model.Upload
}

func NewHandler(ctx context.Context, scene string, uploadId uint) model.Handler {
	handlerObj := &Handler{
		Ctx:      ctx,
		Scene:    scene,
		UploadId: uploadId,
	}
	uploadInfo, _ := daoUpload.Upload.CacheGetInfo(handlerObj.Ctx, handlerObj.UploadId)
	config := uploadInfo[daoUpload.Upload.Columns().UploadConfig].Map()
	config[`upload_id`] = uploadInfo[daoUpload.Upload.Columns().UploadId]
	uploadType := uploadInfo[daoUpload.Upload.Columns().UploadType].Uint()
	if _, ok := uploadFuncMap[uploadType]; !ok {
		uploadType = uploadTypeDef
	}
	switch uploadType {
	case 0: //本地
	case 10: //开源OSS
	case 20: //阿里云OSS
		if gconv.Bool(config[`is_notify`]) {
			config[`callback_url`], _ = url.JoinPath(utils.GetRequestUrl(handlerObj.Ctx, 0), `upload/notify`, uploadInfo[daoUpload.Upload.Columns().UploadId].String())
		}
	}
	handlerObj.upload = NewUpload(ctx, uploadType, config)
	return handlerObj
}

func (handlerThis *Handler) Token(suffix string) (tokenInfo model.TokenInfo, err error) {
	return handlerThis.upload.Token(handlerThis.Ctx, handlerThis.createUploadParam(suffix))
}

func (handlerThis *Handler) Notify(r *ghttp.Request) (notifyInfo model.NotifyInfo, err error) {
	return handlerThis.upload.Notify(handlerThis.Ctx, r)
}

func (handlerThis *Handler) createUploadParam(suffix string) (param model.UploadParam) {
	switch handlerThis.Scene {
	/* case `stsToken`:
	param = model.UploadParam{
		Suffix:  suffix,
		Dir:     `upload/` + gtime.Now().Format(`Ymd`) + `/`,
		Expire:  gtime.Now().Unix() + 60*60,
		MinSize: 0,
		MaxSize: 100 * 1024 * 1024 * 1024,
		Type:    10,
	} */
	default:
		param = model.UploadParam{
			Suffix:  suffix,
			Dir:     filepath.Join(`upload`, gtime.Now().Format(`Ymd`)) + `/`,
			Expire:  gtime.Now().Unix() + 15*60,
			MinSize: 0,
			MaxSize: 1024 * 1024 * 1024,
		}
	}
	/* loginInfo := jbctx.GetLoginInfo(handlerThis.Ctx)
	switch jbctx.GetSceneId(handlerThis.Ctx).String() {
	case consts.SCENE_ID_PLATFORM:
	case consts.SCENE_ID_ORG:
		relId := loginInfo[daoAdmin.Admin.Columns().RelId]
	case consts.SCENE_ID_APP:
	default:
		panic(utils.NewErrorCode(handlerThis.Ctx, 39999998, ``).Error())
	} */
	return
}
