package s3_oss

import (
	"api/internal/utils/upload/model"
	"context"
	"fmt"
	"net/url"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsConfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/sts"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/util/gconv"
	"github.com/gogf/gf/v2/util/grand"
)

type Upload struct {
	Endpoint        string `json:"endpoint"`
	Bucket          string `json:"bucket"`
	Region          string `json:"region"`            //rustfs和minio任意填写兼容S3的格式即可:ch-beijing
	RoleArn         string `json:"role_arn"`          //rustfs和minio任意填写兼容S3的格式即可:arn:aws:iam::123456789012:role/dummy
	AccessKeyId     string `json:"access_key_id"`     //rustfs和minio使用控制台登录账号密码
	AccessKeySecret string `json:"access_key_secret"` //rustfs和minio使用控制台登录账号密码
	config          aws.Config
}

func NewUpload(ctx context.Context, config map[string]any) model.Upload {
	obj := &Upload{}
	gconv.Struct(config, obj)
	if obj.Endpoint == `` || obj.Bucket == `` || obj.Region == `` || obj.RoleArn == `` || obj.AccessKeyId == `` || obj.AccessKeySecret == `` {
		panic(`缺少配置：上传-开源OSS`)
	}
	var err error
	obj.config, err = awsConfig.LoadDefaultConfig(ctx,
		awsConfig.WithCredentialsProvider(credentials.NewStaticCredentialsProvider(obj.AccessKeyId, obj.AccessKeySecret, ``)),
		awsConfig.WithBaseEndpoint(obj.Endpoint),
		awsConfig.WithRegion(obj.Region),
	)
	if err != nil {
		panic(err.Error())
	}
	return obj
}

// 获取Token
func (uploadThis *Upload) Token(ctx context.Context, param model.UploadParam) (tokenInfo model.TokenInfo, err error) {
	tokenInfo = model.TokenInfo{
		Dir:    param.Dir,
		Expire: param.Expire,
		Type:   param.Type,
	}
	tokenInfo.Host, _ = url.JoinPath(uploadThis.Endpoint, uploadThis.Bucket)
	if tokenInfo.Type == 10 {
		stsClient := sts.NewFromConfig(uploadThis.config)
		res, errTmp := stsClient.AssumeRole(ctx, &sts.AssumeRoleInput{
			RoleArn:         &uploadThis.RoleArn,
			RoleSessionName: aws.String(`sts_token`),
			DurationSeconds: aws.Int32(int32(tokenInfo.Expire - gtime.Now().Unix())),
			Policy:          aws.String(fmt.Sprintf(`{"Version": "2012-10-17", "Statement": [{"Effect": "Allow", "Action": ["s3:*"], "Resource": ["arn:aws:s3:::%s/*"]}]}`, filepath.Join(uploadThis.Bucket, tokenInfo.Dir))),
		})
		if errTmp != nil {
			err = errTmp
			return
		}
		tokenInfo.Sts = &model.Sts{
			Endpoint:     uploadThis.Endpoint,
			Bucket:       uploadThis.Bucket,
			Region:       uploadThis.Region,
			AccessId:     *res.Credentials.AccessKeyId,
			AccessSecret: *res.Credentials.SecretAccessKey,
			AccessToken:  *res.Credentials.SessionToken,
			Expiration:   res.Credentials.Expiration.String(),
		}
		return
	}
	point := `.`
	if param.Suffix != `` && strings.HasPrefix(param.Suffix, `.`) {
		point = ``
	}
	tokenInfo.Name = fmt.Sprintf(`%s_%s%s%s`, strconv.FormatInt(gtime.Now().UnixNano(), 36), strings.ToLower(grand.S(6)), point, param.Suffix)
	client := s3.NewFromConfig(uploadThis.config, func(o *s3.Options) { o.UsePathStyle = true }) // 生成预签名上传地址。只能固定到key对应的位置，也就是只能传一个文件
	res, err := s3.NewPresignClient(client).PresignPutObject(ctx, &s3.PutObjectInput{Bucket: &uploadThis.Bucket, Key: aws.String(filepath.Join(tokenInfo.Dir, tokenInfo.Name))}, s3.WithPresignExpires(time.Duration(param.Expire-gtime.Now().Unix())*time.Second))
	filepath.Join(tokenInfo.Dir, tokenInfo.Dir)
	if err != nil {
		return
	}
	tokenInfo.Http = &model.Http{
		Url:    res.URL,
		Method: strings.ToLower(res.Method),
		// Headers: res.SignedHeader,
		// FileKey:  `file`,
		// PathKey:  ``,
		// Data:     map[string]any{},
		// IsNotify: 0,
		IsNotify: 0,
	}
	return
}

// 回调
func (uploadThis *Upload) Notify(ctx context.Context, r *ghttp.Request) (notifyInfo model.NotifyInfo, err error) {
	err = fmt.Errorf(`不支持回调`)
	return
}

/* func (uploadThis *Upload) test(ctx context.Context) {
	client := s3.NewFromConfig(uploadThis.config, func(o *s3.Options) { o.UsePathStyle = true })
	// 查看桶
	resp, err := client.ListBuckets(ctx, &s3.ListBucketsInput{})
	if err != nil {
		gutil.Dump(err.Error())
		return
	}
	for _, b := range resp.Buckets {
		gutil.Dump(b.Name)
	}
	_, err = client.CreateBucket(ctx, &s3.CreateBucketInput{Bucket: aws.String(uploadThis.Bucket)})
	if err != nil {
		gutil.Dump(err.Error())
		return
	}

	_, err = client.DeleteBucket(ctx, &s3.DeleteBucketInput{Bucket: aws.String(uploadThis.Bucket)})
	if err != nil {
		gutil.Dump(err.Error())
		return
	}

	// 查看对象
	respObj, err := client.ListObjectsV2(ctx, &s3.ListObjectsV2Input{Bucket: aws.String(uploadThis.Bucket)})
	if err != nil {
		gutil.Dump(err.Error())
		return
	}
	for _, obj := range respObj.Contents {
		gutil.Dump(obj.Key)
	}

	objKey := `test.txt`
	_, err = client.PutObject(ctx, &s3.PutObjectInput{Bucket: aws.String(uploadThis.Bucket), Key: aws.String(objKey), Body: strings.NewReader(`测试`)})
	if err != nil {
		gutil.Dump(err.Error())
		return
	}

	_, err = client.DeleteObject(ctx, &s3.DeleteObjectInput{Bucket: aws.String(uploadThis.Bucket), Key: aws.String(objKey)})
	if err != nil {
		gutil.Dump(err.Error())
		return
	}

	respObjGet, err := client.GetObject(ctx, &s3.GetObjectInput{Bucket: aws.String(uploadThis.Bucket), Key: aws.String(objKey)})
	if err != nil {
		gutil.Dump(err.Error())
		return
	}
	defer respObjGet.Body.Close()
	data, err := io.ReadAll(respObjGet.Body)
	if err != nil {
		gutil.Dump(err.Error())
		return
	}
	gutil.Dump(data)
} */
