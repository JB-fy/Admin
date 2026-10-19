package model

import "github.com/gogf/gf/v2/net/ghttp"

type Handler interface {
	Token() (tokenInfo TokenInfo, err error)
	Notify(r *ghttp.Request) (notifyInfo NotifyInfo, err error)
	// createUploadParam() (param UploadParam)
}
