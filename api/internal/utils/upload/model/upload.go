package model

import (
	"context"

	"github.com/gogf/gf/v2/net/ghttp"
)

type UploadFunc func(ctx context.Context, config map[string]any) Upload

type Upload interface {
	Token(ctx context.Context, param UploadParam) (tokenInfo TokenInfo, err error)   // 获取Token
	Notify(ctx context.Context, r *ghttp.Request) (notifyInfo NotifyInfo, err error) // 回调
}

type UploadParam struct {
	Dir     string `json:"dir,omitempty" dc:"目录"`
	Expire  int64  `json:"expire,omitempty" dc:"过期时间戳。单位:秒"`
	MinSize int    `json:"min_size,omitempty" dc:"限制上传的文件大小。单位:字节"`
	MaxSize int    `json:"max_size,omitempty" dc:"限制上传的文件大小。单位:字节"` //本地上传需要同步修改配置文件api/manifest/config/config.yaml中的server.clientMaxBodySize字段
	Type    uint8  `json:"type,omitempty" dc:"类型:0-Http上传 10-StsToken上传"`
}

type TokenInfo struct {
	Url     string         `json:"url,omitempty" dc:"地址。Type=10时，即为OSS系统的Endpoint"`
	Data    map[string]any `json:"data,omitempty" dc:"数据。根据type类型返回不同数据"`
	Bucket  string         `json:"bucket,omitempty" dc:"桶"`
	Region  string         `json:"region,omitempty" dc:"区域"`
	Method  string         `json:"method,omitempty" dc:"请求方式。Type=0时，url接口的请求方式"`
	FileKey string         `json:"file_key,omitempty" dc:"文件字段名。Type=0时，url接口上传文件所用的字段名"`
	PathKey string         `json:"path_key,omitempty" dc:"保存路径字段名。Type=0时，url接口上传文件保存路径所用的字段名"`
	Host    string         `json:"host,omitempty" dc:"域名(前端无法获取上传文件访问地址时，用于和目录拼接形成文件访问地址)"`
	Dir     string         `json:"dir,omitempty" dc:"目录"`
	Expire  int64          `json:"expire,omitempty" dc:"过期时间戳。单位:秒"`
	Type    uint8          `json:"type,omitempty" dc:"类型:0-Http上传 10-StsToken上传"`
	IsRes   uint8          `json:"is_res,omitempty" dc:"是否有响应信息:0否 1是"`
	// StsToken上传Data数据格式
	// AccessId         string `json:"access_id,omitempty" dc:"授权ID"`
	// AccessSecret     string `json:"access_secret,omitempty" dc:"授权密钥"`
	// AccessToken      string `json:"access_token,omitempty" dc:"授权Token"`
	// Expiration       string `json:"expiration,omitempty" dc:"过期时间"`
	// CallbackUrl      string `json:"callback_url,omitempty" dc:"回调地址。阿里云OSS用"`
	// CallbackBody     string `json:"callback_body,omitempty" dc:"回调参数。阿里云OSS用"`
	// CallbackBodyType string `json:"callback_body_type,omitempty" dc:"回调方式。阿里云OSS用"`
}

type NotifyInfo struct {
	Url      string `json:"url" dc:"地址"`
	MimeType string `json:"mime_type" dc:"文件类型"`
	Width    uint   `json:"width" dc:"宽度"`
	Height   uint   `json:"height" dc:"高度"`
	Size     uint   `json:"size" dc:"大小。单位:比特"`
}
