/* common.go与funcs.go的区别:
common.go:基于当前框架封装的常用函数（与框架耦合）
funcs.go:基于golang封装的常用函数（不与框架耦合） */

package utils

import (
	"api/internal/consts"
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/gclient"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/genv"
	"github.com/gogf/gf/v2/os/gfile"
	"github.com/gogf/gf/v2/util/gconv"
)

// 是否开发环境
func IsDev(ctx context.Context) bool {
	return g.Cfg().MustGet(ctx, `dev`).Bool()
}

// 生成错误码
func NewCode(ctx context.Context, code int, msg string, dataOpt ...any) gcode.Code {
	var data any
	if len(dataOpt) > 0 {
		data = dataOpt[0]
	}
	if msg == `` {
		msg = g.I18n().T(ctx, `code.`+gconv.String(code))
		if dataTmp, ok := data.(map[string]any); ok {
			if i18nValues, ok := dataTmp[`i18nValues`]; ok {
				msg = fmt.Sprintf(msg, gconv.SliceAny(i18nValues)...)
				delete(dataTmp, `i18nValues`)
			}
		}
	}
	return gcode.New(code, msg, data)
}

// 生成错误
func NewErrorCode(ctx context.Context, code int, msg string, dataOpt ...any) error {
	codeObj := NewCode(ctx, code, msg, dataOpt...)
	return gerror.NewCode(codeObj /* , codeObj.Message() */)
}

// Http返回json
func HttpWriteJson(ctx context.Context, data map[string]any, code int, msg string) {
	resData := map[string]any{
		`code`: code,
		`msg`:  msg,
		`data`: data,
	}
	if msg == `` {
		resData[`msg`] = g.I18n().T(ctx, `code.`+gconv.String(code))
	}
	g.RequestFromCtx(ctx).Response.WriteJson(resData)
}

// 获取当前请求Url
func GetRequestUrl(ctx context.Context, flag int) (url string) {
	r := g.RequestFromCtx(ctx)
	switch flag {
	case 0: //http(s)://www.xxxx.com
		url = strings.ReplaceAll(r.GetUrl(), r.URL.String(), ``)
	case 1: //http(s)://www.xxxx.com/test
		url = strings.ReplaceAll(r.GetUrl(), r.URL.String(), ``) + r.URL.Path
	case 2: //http(s)://www.xxxx.com/test?a=1&b=2
		url = r.GetUrl()
	case 10, 20: //http(s)://外网IP:端口	//http(s)://内网IP:端口
		url = r.GetUrl()
		ip := genv.Get(consts.ENV_SERVER_NETWORK_IP).String()
		if flag == 20 {
			ip = genv.Get(consts.ENV_SERVER_LOCAL_IP).String()
		}
		addr := ctx.Value(http.ServerContextKey).(*http.Server).Addr
		if strings.HasPrefix(url, `https`) {
			if portOfHttps := r.Server.GetListenedHTTPSPort(); portOfHttps != -1 {
				addr = `:` + gconv.String(portOfHttps)
			} else {
				url = strings.Replace(url, `https`, `http`, 1)
			}
		}
		url = strings.ReplaceAll(url, r.Host+r.URL.String(), ip+addr)
	}
	return
}

// 保存文件
func SaveFileBytes(ctx context.Context, savePath string, fileBytes []byte, isHttps bool, isPort bool, serverNameOpt ...string) (fileUrl string, filePath string, err error) {
	serverPath := `server`
	if len(serverNameOpt) > 0 && serverNameOpt[0] != `` {
		serverPath = `server.` + serverNameOpt[0]
	} else if r := g.RequestFromCtx(ctx); r != nil {
		if serverName := r.Server.GetName(); serverName != ghttp.DefaultServerName {
			serverPath = `server.` + serverName
		}
	}

	filePath = filepath.Join(gfile.SelfDir(), g.Cfg().MustGet(ctx, serverPath+`.serverRoot`).String(), savePath)
	err = gfile.PutBytes(filePath, fileBytes)
	if err != nil {
		return
	}
	scheme := `http`
	if isHttps {
		scheme = `https`
	}
	port := ``
	if isPort {
		port = strings.Split(g.Cfg().MustGet(ctx, serverPath+`.address`).String(), `,`)[0]
		if isHttps {
			port = strings.Split(g.Cfg().MustGet(ctx, serverPath+`.httpsAddr`).String(), `,`)[0]
		}
	}
	fileUrl = fmt.Sprintf(`%s://%s%s/%s`, scheme, genv.Get(consts.ENV_SERVER_NETWORK_IP).String(), port, savePath)
	return
}

// 获取文件（通用）
func GetFile(ctx context.Context, fileUrl string) (file io.ReadCloser, err error) {
	for _, ip := range []string{genv.Get(consts.ENV_SERVER_NETWORK_IP).String(), genv.Get(consts.ENV_SERVER_LOCAL_IP).String()} {
		if ip != `` && strings.Contains(fileUrl, ip) {
			return GetFileByLocal(ctx, fileUrl)
		}
	}
	return GetFileByRemote(ctx, fileUrl)
}

// 获取文件（本地文件）
func GetFileByLocal(ctx context.Context, fileUrl string, serverNameOpt ...string) (file io.ReadCloser, err error) {
	serverRoot := `server.serverRoot`
	if len(serverNameOpt) > 0 && serverNameOpt[0] != `` {
		serverRoot = `server.` + serverNameOpt[0] + `.serverRoot`
	} else if r := g.RequestFromCtx(ctx); r != nil {
		if serverName := r.Server.GetName(); serverName != ghttp.DefaultServerName {
			serverRoot = `server.` + serverName + `.serverRoot`
		}
	}
	urlObj, err := url.Parse(fileUrl)
	file, err = os.Open(g.Cfg().MustGet(ctx, serverRoot).String() + urlObj.Path)
	return
}

// 获取文件（远程文件）
func GetFileByRemote(ctx context.Context, fileUrl string, retryNumOpt ...uint8) (file io.ReadCloser, err error) {
	retryNum := uint8(1)
	if len(retryNumOpt) > 0 && retryNumOpt[0] > 0 {
		retryNum = retryNumOpt[0]
	}
	var res *gclient.Response
	for range retryNum {
		res, err = NewHttpClient(ctx).Get(ctx, fileUrl)
		if err != nil {
			time.Sleep(time.Second)
			continue
		}
		if location := res.Request.URL.String(); fileUrl != location {
			res.Close()
			return GetFileByRemote(ctx, location, retryNumOpt...)
		}
		if res.StatusCode == http.StatusOK {
			file = res.Body
			return
		}
		res.Close()
		err = fmt.Errorf(`文件地址已失效(http_status:%d):%s`, res.StatusCode, fileUrl)
		if res.StatusCode >= 500 {
			time.Sleep(time.Second)
			continue
		}
		return
	}
	return
}

// 列表转树状
func Tree(list []map[string]any, id any, priKey string, pidKey string) (tree []map[string]any) {
	idStr := gconv.String(id)
	/* for index, info := range list {
		if gconv.String(info[pidKey]) == idStr {
			info[`children`] = Tree(list[(index+1):], info[priKey], priKey, pidKey)
			tree = append(tree, info)
		}
	} */
	var priKeyIndexMap = make(map[string]int, len(list))
	for index, info := range list {
		// info[`children`] = []map[string]any{}
		priKeyIndexMap[gconv.String(info[priKey])] = index
	}
	for _, info := range list {
		pidStr := gconv.String(info[pidKey])
		if pidStr == idStr {
			tree = append(tree, info)
		} else if pIndex, ok := priKeyIndexMap[pidStr]; ok {
			if _, ok = list[pIndex][`children`].([]map[string]any); !ok {
				list[pIndex][`children`] = []map[string]any{}
			}
			list[pIndex][`children`] = append(list[pIndex][`children`].([]map[string]any), info)
		}
	}
	return
}
