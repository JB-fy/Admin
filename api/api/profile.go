package api

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

/*--------个人信息 开始--------*/
type ProfileInfoReq struct {
	g.Meta `path:"/profile/info" method:"post" tags:"我的" sm:"个人信息"`
	CommonAllTokenHeaderReq
}

type ProfileInfoRes struct {
	Info ProfileInfo `json:"info" dc:"详情"`
}

type ProfileInfo struct {
	AdminId   *uint          `json:"admin_id,omitempty" dc:"管理员ID"`
	SceneId   *string        `json:"scene_id,omitempty" dc:"场景ID"`
	RelId     *uint          `json:"rel_id,omitempty" dc:"关联ID。根据scene_id对应不同表"`
	AdminType *uint          `json:"admin_type,omitempty" dc:"类型：0默认"`
	Account   *string        `json:"account,omitempty" dc:"账号"`
	Phone     *string        `json:"phone,omitempty" dc:"手机"`
	Email     *string        `json:"email,omitempty" dc:"邮箱"`
	AuthType  *uint          `json:"auth_type,omitempty" dc:"授权类型：0微信"`
	Openid    *string        `json:"openid,omitempty" dc:"openid"`
	Unionid   *string        `json:"unionid,omitempty" dc:"unionid"`
	Nickname  *string        `json:"nickname,omitempty" dc:"昵称"`
	Avatar    *string        `json:"avatar,omitempty" dc:"头像"`
	Gender    *uint          `json:"gender,omitempty" dc:"性别：0未设置 1男 2女"`
	Birthday  *string        `json:"birthday,omitempty" dc:"生日"`
	Address   *string        `json:"address,omitempty" dc:"地址"`
	IsSuper   *uint          `json:"is_super,omitempty" dc:"超管：0否 1是"`
	IsStop    *uint          `json:"is_stop,omitempty" dc:"停用：0否 1是"`
	UpdatedAt *gtime.Time    `json:"updated_at,omitempty" dc:"更新时间"`
	CreatedAt *gtime.Time    `json:"created_at,omitempty" dc:"创建时间"`
	RelInfo   map[string]any `json:"rel_info,omitempty" dc:"关联信息"`
}

/*--------个人信息 结束--------*/

/*--------修改个人信息 开始--------*/
type ProfileUpdateData struct {
	Account *string `json:"account,omitempty" v:"max-length:20|regex:^[\\p{L}][\\p{L}\\p{N}_]{3,}$" dc:"账号"`
	Phone   *string `json:"phone,omitempty" v:"max-length:20|phone" dc:"手机"`
	Email   *string `json:"email,omitempty" v:"max-length:60|email" dc:"邮箱"`
	// AuthType       *uint   `json:"auth_type,omitempty" v:"in:0" dc:"授权类型：0微信"`
	// Openid         *string `json:"openid,omitempty" v:"max-length:60" dc:"openid"`
	// Unionid        *string `json:"unionid,omitempty" v:"max-length:60" dc:"unionid"`
	Nickname *string `json:"nickname,omitempty" v:"max-length:30" dc:"昵称"`
	Avatar   *string `json:"avatar,omitempty" v:"max-length:200|url" dc:"头像"`
	Gender   *uint   `json:"gender,omitempty" v:"in:0,1,2" dc:"性别：0未设置 1男 2女"`
	Birthday *string `json:"birthday,omitempty" v:"date-format:Y-m-d" dc:"生日"`
	Address  *string `json:"address,omitempty" v:"max-length:120" dc:"地址"`
	// IsSuper        *uint   `json:"is_super,omitempty" v:"in:0,1" dc:"超管：0否 1是"`
	Password   *string `json:"password,omitempty" v:"size:32" dc:"新密码。加密后发送，公式：md5(新密码)"` //密码。md5保存
	IdCardNo   *string `json:"id_card_no,omitempty" v:"required-with:IdCardName|max-length:30" dc:"身份证号码"`
	IdCardName *string `json:"id_card_name,omitempty" v:"required-with:IdCardNo|max-length:30" dc:"身份证姓名"`
	// IdCardGender   *uint   `json:"id_card_gender,omitempty" v:"in:0,1,2" dc:"身份证性别：0未设置 1男 2女"`
	// IdCardBirthday *string `json:"id_card_birthday,omitempty" v:"date-format:Y-m-d" dc:"身份证生日"`
	// IdCardAddress  *string `json:"id_card_address,omitempty" v:"max-length:120" dc:"身份证地址"`
	PasswordToCheck        *string `json:"password_to_check,omitempty" v:"required-with:Account|size:32|different:Password" dc:"旧密码。加密后发送，公式：md5(新密码)。修改手机，邮箱，账号，密码用，password_to_check,sms_code_to_password,email_code_to_password传一个即可"`
	SmsCodeToPassword      *string `json:"sms_code_to_password,omitempty" v:"size:4" dc:"短信验证码。修改密码用，password_to_check,sms_code_to_password,email_code_to_password传一个即可"`
	SmsCodeToBindPhone     *string `json:"sms_code_to_bind_phone,omitempty" v:"required-with:Phone|size:4" dc:"短信验证码。绑定手机用"`
	SmsCodeToUnbingPhone   *string `json:"sms_code_to_unbing_phone,omitempty" v:"size:4" dc:"短信验证码。解绑手机用"`
	EmailCodeToPassword    *string `json:"email_code_to_password,omitempty" v:"size:4" dc:"邮箱验证码。修改密码用，password_to_check,sms_code_to_password,email_code_to_password传一个即可"`
	EmailCodeToBindEmail   *string `json:"email_code_to_bind_email,omitempty" v:"required-with:Email|size:4" dc:"邮箱验证码。绑定邮箱用"`
	EmailCodeToUnbingEmail *string `json:"email_code_to_unbing_email,omitempty" v:"size:4" dc:"邮箱验证码。解绑邮箱用"`
}

type ProfileUpdateReq struct {
	g.Meta `path:"/profile/update" method:"post" tags:"我的" sm:"修改个人信息"`
	CommonAllTokenHeaderReq
	ProfileUpdateData
}

/*--------修改个人信息 结束--------*/
