package utils

import (
	"context"
	"io"
	"mime/multipart"
	"net"
	"net/http"
	"net/url"
	"sync"
	"time"

	"github.com/gogf/gf/v2/crypto/gmd5"
	"github.com/gogf/gf/v2/encoding/gjson"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/gclient"
	"github.com/gogf/gf/v2/util/gconv"
	"golang.org/x/sync/singleflight"
)

type HttpClient struct {
	*gclient.Client
	config HttpClientConfig
}

type HttpClientConfig struct {
	Timeout        time.Duration         `json:"timeout,omitempty"`
	Header         map[string]string     `json:"header,omitempty"` //注意：包含状态类字段（如不同用户Token）时，会导致大量客户端占用内存，建议设置一个HandlerFunc方法统一处理
	ProxyUrl       string                `json:"proxy_url,omitempty"`
	ClientCode     string                `json:"client_code,omitempty"` //客户端标识。当HandlerFuncArr和Transport有值时必须设置，用于区分不同客户端
	HandlerFuncArr []gclient.HandlerFunc `json:"-"`
	Transport      http.RoundTripper     `json:"-"`
	KeepAlive      bool                  `json:"keep_alive,omitempty"` //g.Client()默认禁用。改成手动设置
	IsFileUpload   bool                  `json:"is_file_upload,omitempty"`
}

var (
	httpClientMap sync.Map
	httpClientSfg singleflight.Group
)

func NewHttpClient(ctx context.Context, configOpt ...HttpClientConfig) (obj *HttpClient) {
	config := HttpClientConfig{}
	if len(configOpt) > 0 {
		config = configOpt[0]
	}
	key := gmd5.MustEncrypt(gjson.MustEncode(config))
	objTmp, ok := httpClientMap.Load(key)
	if !ok {
		objTmp, _, _ = httpClientSfg.Do(key, func() (obj any, err error) {
			client := g.Client()
			if config.Transport != nil {
				client.Client.Transport = config.Transport
			} else if transport, ok := client.Client.Transport.(*http.Transport); ok {
				// client.Client.Transport = http.DefaultTransport
				if config.Timeout == 0 || config.Timeout > transport.ResponseHeaderTimeout { //g.Client()默认设置30秒，如果config.Timeout大于30秒基本等于无效
					transport.ResponseHeaderTimeout = 0
				}
				if config.KeepAlive {
					transport.DisableKeepAlives = false
					transport.IdleConnTimeout = 55 * time.Second
				}
				transport.DialContext = (&net.Dialer{Timeout: 5 * time.Second, KeepAlive: 30 * time.Second}).DialContext //TCP连接超时默认30秒，建议调小
				// transport.TLSHandshakeTimeout = 10 * time.Second
			}
			client.SetTimeout(config.Timeout)
			client.SetHeaderMap(config.Header)
			client.SetProxy(config.ProxyUrl)
			client.Use(config.HandlerFuncArr...)
			if config.IsFileUpload {
				client.Use(func(c *gclient.Client, r *http.Request) (resp *gclient.Response, err error) {
					query := r.URL.Query()
					if formDataContentType := query.Get(`formDataContentType`); formDataContentType != `` {
						r.Header.Set(`Content-Type`, formDataContentType)
						query.Del(`formDataContentType`)
						r.URL.RawQuery = query.Encode()
					}
					resp, err = c.Next(r)
					return
				})
			}
			/* client.Use(func(c *gclient.Client, r *http.Request) (resp *gclient.Response, err error) {
				resp, err = c.Next(r)
				if err != nil {
					if msg := err.Error(); strings.Contains(msg, `dial tcp`) && !strings.Contains(msg, `no such host`) {
						err = NewErrorCode(ctx, 99999998, fmt.Sprintf(`TCP连接错误:%s`, msg))
					}
				}
				return
			}) */
			obj = &HttpClient{
				Client: client,
				config: config,
			}
			httpClientMap.Store(key, obj)
			return
		})
	}
	obj = objTmp.(*HttpClient)
	return
}

func (clientThis *HttpClient) PostFile(ctx context.Context, httpUrl string, param map[string]any, fileBytes []byte, fileFieldName string, fileName string) (res *gclient.Response, err error) {
	buf := BytesBufferPoolGet()
	defer BytesBufferPoolPut(buf)
	writer := multipart.NewWriter(buf)
	for k, v := range gconv.MapStrStr(param) {
		err = writer.WriteField(k, v)
		if err != nil {
			return
		}
	}
	var file io.Writer
	file, err = writer.CreateFormFile(fileFieldName, fileName)
	if err != nil {
		return
	}
	_, err = file.Write(fileBytes)
	if err != nil {
		return
	}
	err = writer.Close()
	if err != nil {
		return
	}

	if clientThis.config.IsFileUpload {
		// 将writer.FormDataContentType()当作query传递，在拦截器中识别并设置Content-Type头。减少频繁复制客户端
		parseUrl, _ := url.Parse(httpUrl)
		parseUrlQuery := parseUrl.Query()
		parseUrlQuery.Set(`formDataContentType`, writer.FormDataContentType())
		parseUrl.RawQuery = parseUrlQuery.Encode()
		res, err = clientThis.Post(ctx, parseUrl.String(), buf)
		return
	}
	// ContentType方法会复制一个新客户端，而每次上传只是Content-Type头不一样而已，没必要每次都复制一个新客户端
	res, err = clientThis.ContentType(writer.FormDataContentType()).Post(ctx, httpUrl, buf)
	return
}

func (clientThis *HttpClient) IsExistFile(ctx context.Context, httpUrl string) (isExist bool, err error) {
	res, err := clientThis.Head(ctx, httpUrl)
	if err != nil {
		return
	}
	defer res.Close()
	isExist = res.StatusCode == http.StatusOK
	return
}
