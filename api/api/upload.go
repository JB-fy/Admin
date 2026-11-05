package api

import (
	"api/internal/utils/upload/model"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
)

/*--------获取Token 开始--------*/
type UploadTokenReq struct {
	g.Meta `path:"/token" method:"get,post" tags:"上传" sm:"获取Token"`
	CommonAllTokenHeaderReq
	Scene  string `json:"scene" v:"" dc:"上传场景"`
	Suffix string `json:"suffix" v:"" dc:"文件后缀。OSS预签名上传地址会固定文件名，需保留文件后缀时必填"`
}

type UploadTokenRes struct {
	model.TokenInfo
}

/*--------获取Token 结束--------*/

/*--------回调 开始--------*/
type UploadNotifyReq struct {
	g.Meta `path:"/notify/:upload_id" method:"get,post" tags:"上传" sm:"回调"`
	CommonHeaderReq
	UploadId uint `json:"upload_id" v:"required|between:1,4294967295" in:"path" dc:"上传ID"`
	// 本地上传请求参数
	Dir    string            `json:"dir" v:"" dc:"上传目录"`    //required
	Expire string            `json:"expire" v:"" dc:"过期时间"` //required
	Rand   string            `json:"rand" v:"" dc:"随机字符串"`  //required
	Sign   string            `json:"sign" v:"" dc:"签名"`     //required
	Key    string            `json:"key" v:"" dc:"文件名称"`
	File   *ghttp.UploadFile `json:"file" v:"" dc:"上传文件"` //required
}

type UploadNotifyRes struct {
	model.NotifyInfo
}

/*--------回调 结束--------*/
