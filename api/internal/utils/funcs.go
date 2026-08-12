/* common.go与funcs.go的区别：
common.go：基于当前框架封装的常用函数（与框架耦合）
funcs.go：基于golang封装的常用函数（不与框架耦合） */

package utils

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"reflect"
	"runtime"
	"strings"
	"sync"
	"unicode/utf8"

	"github.com/gogf/gf/v2/os/gfile"
	"golang.org/x/tools/imports"
)

var stringsBuilderPool = sync.Pool{
	New: func() any {
		return new(strings.Builder)
	},
}

// 返回值必须在使用完成后，才可以放回对象池
func StringsBuilderPoolGet() *strings.Builder {
	builder := stringsBuilderPool.Get().(*strings.Builder)
	return builder
}

func StringsBuilderPoolPut(builder *strings.Builder) {
	builder.Reset()
	stringsBuilderPool.Put(builder)
}

var bytesBufferPool = sync.Pool{
	New: func() any {
		return new(bytes.Buffer)
	},
}

// 返回值必须在使用完成后，才可以放回对象池。注意：因为buf.Bytes()返回的是底层切片引用，故当buf.Bytes()的返回值还再使用时，也不能将buf放回对象池
func BytesBufferPoolGet() *bytes.Buffer {
	buf := bytesBufferPool.Get().(*bytes.Buffer)
	return buf
}

func BytesBufferPoolPut(buf *bytes.Buffer) {
	buf.Reset()
	bytesBufferPool.Put(buf)
}

var bytesReaderPool = sync.Pool{
	New: func() any {
		return bytes.NewReader(nil)
	},
}

// 返回值必须在使用完成后，才可以放回对象池
func BytesReaderPoolGet(b []byte) *bytes.Reader {
	reader := bytesReaderPool.Get().(*bytes.Reader)
	reader.Reset(b)
	return reader
}

func BytesReaderPoolPut(reader *bytes.Reader) {
	reader.Reset(nil)
	bytesReaderPool.Put(reader)
}

// 获取服务器外网ip
func GetServerNetworkIp() string {
	for _, v := range []string{`http://ip.3322.net`, `http://ip.qaros.com`, `ifconfig.me`, `https://ipinfo.io/ip`, `https://checkip.amazonaws.com`, `https://icanhazip.com`, `https://api.ipify.org`} {
		cmd := exec.Command(`/bin/bash`, `-c`, `curl -s --max-time 3 `+v)
		output, _ := cmd.Output()
		if ip := strings.TrimSpace(string(output)); ip != `` {
			return ip
		}
	}
	panic(`获取外网IP失败`)
}

// 获取服务器内网ip
func GetServerLocalIp() string {
	cmd := exec.Command(`/bin/bash`, `-c`, `hostname -I | awk '{printf "%s", $1}'`)
	output, _ := cmd.Output()
	if ip := strings.TrimSpace(string(output)); ip != `` {
		return ip
	}
	panic(`获取内网IP失败`)
}

// 获取调用该函数的上层第几个函数的函数名
func GetMethodName(skip int) (methodName string) {
	if pc, _, _, ok := runtime.Caller(skip); ok {
		fullName := runtime.FuncForPC(pc).Name()
		parts := strings.Split(fullName, `.`)
		methodName = parts[len(parts)-1]
	}
	return
}

// 文件代码格式化
func FilePutFormat(filePath string, src ...byte) (err error) {
	contentFormat, err := imports.Process(filePath, src, nil)
	if err != nil {
		if src == nil {
			return
		}
		contentFormat = src
	}
	return gfile.PutBytes(filePath, contentFormat)
}

// 文件逐行读取。框架gfile.ReadLines()方法在行数据超过默认的缓冲区大小（一般4KB）时，scanner.Scan()这行代码会返回false中断执行
func FileReadLine(file io.Reader, callback func(line []byte) (bool, error)) (err error) {
	reader := bufio.NewReader(file)
	var line []byte
	var isPrefix bool
	var fullLine []byte
	var isBreak bool
	for {
		line, isPrefix, err = reader.ReadLine()
		if err != nil && err != bufio.ErrBufferFull {
			if err == io.EOF {
				return nil
			}
			return
		}
		fullLine = append(fullLine, line...)
		if isPrefix {
			continue
		}
		if isBreak, err = callback(fullLine); isBreak || err != nil {
			return
		}
		fullLine = fullLine[:0]
	}
}

// 本地文件逐行读取
func FileReadLineByLocal(filePath string, callback func(line []byte) (bool, error)) (err error) {
	file, err := os.Open(filePath)
	if err != nil {
		return
	}
	defer file.Close()
	return FileReadLine(file, callback)
}

// 远程文件逐行读取
func FileReadLineByRemote(ctx context.Context, fileUrl string, callback func(line []byte) (bool, error)) (err error) {
	res, err := NewHttpClient(ctx).Get(ctx, fileUrl)
	if err != nil {
		return
	}
	defer res.Close()
	return FileReadLine(res.Body, callback)
}

// 十进制转其它进制
func DecimalToBase(decimal int, base int) (numStr string /* , err error */) {
	if base < 2 || base > 36 {
		/* err = errors.New(`base必须是2~36进制`)
		return */
		panic(`base必须是2~36进制`)
	}
	if decimal == 0 {
		numStr = `0`
		return
	}
	chars := `0123456789abcdefghijklmnopqrstuvwxyz`
	for decimal > 0 {
		remainder := decimal % base
		numStr = string(chars[remainder]) + numStr
		decimal /= base
	}
	return
}

// 其它进制转十进制
func BaseToDecimal(numStr string, base int) (decimal int /* , err error */) {
	if base < 2 || base > 36 {
		/* err = errors.New(`base必须是2~36进制`)
		return */
		panic(`base必须是2~36进制`)
	}
	if numStr == `` {
		/* err = errors.New(`numStr不是符合base对应进制的字符串`)
		return */
		panic(`numStr不是符合base对应进制的字符串`)
	}
	chars := `0123456789abcdefghijklmnopqrstuvwxyz`
	chars = chars[:base]
	numStr = strings.ToLower(numStr)
	for _, v := range numStr {
		remainder := strings.IndexRune(chars, v)
		if remainder == -1 {
			/* err = errors.New(`numStr不是符合base对应进制的字符串`)
			return */
			panic(`numStr不是符合base对应进制的字符串`)
		}
		decimal = decimal*base + remainder
	}
	return
}

type MyInteger interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 | ~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 | ~uintptr
}

// 获取公约数
func GetCommonDivisor[T MyInteger](a, b T) T {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

// 获取比例
func GetRatio[T MyInteger](a, b T) string {
	if a == 0 || b == 0 {
		return `0:0`
	}
	g := GetCommonDivisor(a, b)
	return fmt.Sprintf(`%d:%d`, a/g, b/g)
}

// 获取字符串匹配率
func GetMatchOfStr(str1, str2 string, countSoure bool) float64 {
	set1 := make(map[rune]int)
	for _, v := range str1 {
		set1[v]++
	}
	set2 := make(map[rune]int)
	for _, v := range str2 {
		set2[v]++
	}
	return GetMatchOfSet(set1, set2, countSoure)
}

// 获取字符串匹配率（集）
func GetMatchOfSet(set1, set2 map[rune]int, countSoure bool) float64 {
	set := set1
	if countSoure {
		set = set2
	}
	if len(set) == 0 {
		return 0
	}
	count := 0
	for _, v := range set {
		count += v
	}
	countOfIn := 0
	for k, count1 := range set1 {
		if count2, ok := set2[k]; ok {
			countOfIn += min(count1, count2)
		}
	}
	return float64(countOfIn) / float64(count)
}

// 获取字符串长度。汉字只算2个长度
func ZhStrLen(str string) int {
	length := 0
	for _, v := range str {
		/* if unicode.Is(unicode.Han, v) {	//【】这些符号不能识别成中文
			length += 2
		} else {
			length += 1
		} */
		length += min(utf8.RuneLen(v), 2)
	}
	return length
}

// 字符串只保留多少长度。汉字只算2个长度
func ZhStrSub(str string, length int) string {
	if length <= 0 || ZhStrLen(str) <= length {
		return str
	}
	index := 0
	for _, v := range str {
		runeLen := utf8.RuneLen(v)
		if length -= min(runeLen, 2); length < 0 {
			break
		}
		index += runeLen
	}
	return str[:index]
}

// 删除特殊字符
func ZhStrTrim(str string) string {
	return NewRegexp(`[^\p{P}\p{L}\p{N} ']+`).ReplaceAllString(strings.TrimSpace(str), ``)
	// str = strings.TrimSpace(str)
	// return strings.Map(func(r rune) rune {
	// 	if unicode.IsLetter(r) || unicode.IsNumber(r) || unicode.IsPunct(r) || r == ' ' || r == '\'' {
	// 		return r
	// 	}
	// 	return -1
	// }, str)
}

// 从结构体中获取对应字段的值
func GetValueFromStruct(Obj any, name string) (val any) {
	v := reflect.ValueOf(Obj)

	for {
		if v.Kind() != reflect.Ptr {
			break
		}
		v = v.Elem()
	}
	if v.Kind() != reflect.Struct {
		return nil
	}

	field := v.FieldByName(name)
	if !field.IsValid() {
		return nil
	}

	val = field.Interface()
	return
}
