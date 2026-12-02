package admin

import (
	"api/api"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// 共用详情。list,info,tree等接口返回时用，但返回默认字段有差异。可根据需要在controller对应的defaultField中补充所需字段
type AdminInfo struct {
	Id             *uint       `json:"id,omitempty" dc:"ID"`
	Label          *string     `json:"label,omitempty" dc:"标签。常用于前端组件"`
	AdminId        *uint       `json:"admin_id,omitempty" dc:"管理员ID"`
	SceneId        *string     `json:"scene_id,omitempty" dc:"场景ID"`
	RelId          *uint       `json:"rel_id,omitempty" dc:"关联ID。根据scene_id对应不同表"`
	AdminType      *uint8      `json:"admin_type,omitempty" dc:"类型：0默认"`
	Account        *string     `json:"account,omitempty" dc:"账号"`
	Phone          *string     `json:"phone,omitempty" dc:"手机"`
	Email          *string     `json:"email,omitempty" dc:"邮箱"`
	AuthType       *uint8      `json:"auth_type,omitempty" dc:"授权类型：0无 1微信"`
	Openid         *string     `json:"openid,omitempty" dc:"openid"`
	Unionid        *string     `json:"unionid,omitempty" dc:"unionid"`
	Nickname       *string     `json:"nickname,omitempty" dc:"昵称"`
	Avatar         *string     `json:"avatar,omitempty" dc:"头像"`
	Gender         *uint8      `json:"gender,omitempty" dc:"性别：0未设置 1男 2女"`
	Birthday       *string     `json:"birthday,omitempty" dc:"生日"`
	Address        *string     `json:"address,omitempty" dc:"地址"`
	IsSuper        *uint8      `json:"is_super,omitempty" dc:"超管：0否 1是"`
	IdCardNo       *string     `json:"id_card_no,omitempty" dc:"身份证号码"`
	IdCardName     *string     `json:"id_card_name,omitempty" dc:"身份证姓名"`
	IdCardGender   *uint8      `json:"id_card_gender,omitempty" dc:"身份证性别：0未设置 1男 2女"`
	IdCardBirthday *string     `json:"id_card_birthday,omitempty" dc:"身份证生日"`
	IdCardAddress  *string     `json:"id_card_address,omitempty" dc:"身份证地址"`
	RoleIdArr      []uint      `json:"role_id_arr,omitempty" dc:"角色ID"`
	IsStop         *uint8      `json:"is_stop,omitempty" dc:"停用：0否 1是"`
	UpdatedAt      *gtime.Time `json:"updated_at,omitempty" dc:"更新时间"`
	CreatedAt      *gtime.Time `json:"created_at,omitempty" dc:"创建时间"`
	SceneName      *string     `json:"scene_name,omitempty" dc:"场景"`
	RelName        *string     `json:"rel_name,omitempty" dc:"关联"`
}

type AdminFilter struct {
	Id             *uint       `json:"id,omitempty" v:"between:1,4294967295" dc:"ID"`
	IdArr          []uint      `json:"id_arr,omitempty" v:"distinct|foreach|between:1,4294967295" dc:"ID数组"`
	ExcId          *uint       `json:"exc_id,omitempty" v:"between:1,4294967295" dc:"排除ID"`
	ExcIdArr       []uint      `json:"exc_id_arr,omitempty" v:"distinct|foreach|between:1,4294967295" dc:"排除ID数组"`
	Label          string      `json:"label,omitempty" v:"max-length:30|regex:^[\\p{L}\\p{N}_-]+$" dc:"搜索关键词。常用于前端组件"`
	TimeRangeStart *gtime.Time `json:"time_range_start,omitempty" v:"date-format:Y-m-d H:i:s" dc:"开始时间：YYYY-mm-dd HH:ii:ss"`
	TimeRangeEnd   *gtime.Time `json:"time_range_end,omitempty" v:"date-format:Y-m-d H:i:s|after-equal:TimeRangeStart" dc:"结束时间：YYYY-mm-dd HH:ii:ss"`
	AdminId        *uint       `json:"admin_id,omitempty" v:"between:1,4294967295" dc:"管理员ID"`
	SceneId        string      `json:"scene_id,omitempty" v:"max-length:15" dc:"场景ID"`
	RelId          *uint       `json:"rel_id,omitempty" v:"between:0,4294967295" dc:"关联ID。根据scene_id对应不同表"`
	AdminType      *uint8      `json:"admin_type,omitempty" v:"in:0" dc:"类型：0默认"`
	Account        string      `json:"account,omitempty" v:"max-length:20|regex:^[\\p{L}][\\p{L}\\p{N}_]{3,}$" dc:"账号"`
	Phone          string      `json:"phone,omitempty" v:"max-length:20|phone" dc:"手机"`
	Email          string      `json:"email,omitempty" v:"max-length:60|email" dc:"邮箱"`
	AuthType       *uint8      `json:"auth_type,omitempty" v:"in:0,1" dc:"授权类型：0无 1微信"`
	Nickname       string      `json:"nickname,omitempty" v:"max-length:30" dc:"昵称"`
	Gender         *uint8      `json:"gender,omitempty" v:"in:0,1,2" dc:"性别：0未设置 1男 2女"`
	Birthday       *gtime.Time `json:"birthday,omitempty" v:"date-format:Y-m-d" dc:"生日"`
	IsSuper        *uint8      `json:"is_super,omitempty" v:"in:0,1" dc:"超管：0否 1是"`
	IdCardNo       string      `json:"id_card_no,omitempty" v:"max-length:30" dc:"身份证号码"`
	IdCardName     string      `json:"id_card_name,omitempty" v:"max-length:30" dc:"身份证姓名"`
	IdCardGender   *uint8      `json:"id_card_gender,omitempty" v:"in:0,1,2" dc:"身份证性别：0未设置 1男 2女"`
	IdCardBirthday *gtime.Time `json:"id_card_birthday,omitempty" v:"date-format:Y-m-d" dc:"身份证生日"`
	RoleId         *uint       `json:"role_id,omitempty" v:"between:1,4294967295" dc:"角色ID"`
	IsStop         *uint8      `json:"is_stop,omitempty" v:"in:0,1" dc:"停用：0否 1是"`
}

/*--------列表 开始--------*/
type AdminListReq struct {
	g.Meta `path:"/admin/list" method:"post" tags:"平台后台/权限管理/管理员" sm:"列表"`
	api.CommonPlatformHeaderReq
	api.CommonListReq
	Filter AdminFilter `json:"filter" dc:"过滤条件"`
}

type AdminListRes struct {
	Count int         `json:"count" dc:"总数"`
	List  []AdminInfo `json:"list" dc:"列表"`
}

/*--------列表 结束--------*/

/*--------详情 开始--------*/
type AdminInfoReq struct {
	g.Meta `path:"/admin/info" method:"post" tags:"平台后台/权限管理/管理员" sm:"详情"`
	api.CommonPlatformHeaderReq
	api.CommonInfoReq
	Id uint `json:"id" v:"required|between:1,4294967295" dc:"ID"`
}

type AdminInfoRes struct {
	Info AdminInfo `json:"info" dc:"详情"`
}

/*--------详情 结束--------*/

/*--------新增 开始--------*/
type AdminCreateData struct {
	SceneId *string `json:"scene_id,omitempty" v:"required|max-length:15" dc:"场景ID"`
	RelId   *uint   `json:"rel_id,omitempty" v:"between:0,4294967295" dc:"关联ID。根据scene_id对应不同表"`
	// AdminType      *uint8  `json:"admin_type,omitempty" v:"in:0" dc:"类型：0默认"`
	Account *string `json:"account,omitempty" v:"required-without-all:Phone,Email|max-length:20|regex:^[\\p{L}][\\p{L}\\p{N}_]{3,}$" dc:"账号"`
	Phone   *string `json:"phone,omitempty" v:"required-without-all:Email,Account|max-length:20|phone" dc:"手机"`
	Email   *string `json:"email,omitempty" v:"required-without-all:Phone,Account|max-length:60|email" dc:"邮箱"`
	// AuthType       *uint8  `json:"auth_type,omitempty" v:"in:0,1" dc:"授权类型：0无 1微信"`
	// Openid         *string `json:"openid,omitempty" v:"max-length:60" dc:"openid"`
	// Unionid        *string `json:"unionid,omitempty" v:"max-length:60" dc:"unionid"`
	Nickname *string `json:"nickname,omitempty" v:"max-length:30" dc:"昵称"`
	Avatar   *string `json:"avatar,omitempty" v:"max-length:200|url" dc:"头像"`
	Gender   *uint8  `json:"gender,omitempty" v:"in:0,1,2" dc:"性别：0未设置 1男 2女"`
	Birthday *string `json:"birthday,omitempty" v:"date-format:Y-m-d" dc:"生日"`
	Address  *string `json:"address,omitempty" v:"max-length:120" dc:"地址"`
	// IsSuper        *uint8  `json:"is_super,omitempty" v:"in:0,1" dc:"超管：0否 1是"`
	Password *string `json:"password,omitempty" v:"required|size:32" dc:"密码。md5保存"`
	// IdCardNo       *string `json:"id_card_no,omitempty" v:"max-length:30" dc:"身份证号码"`
	// IdCardName     *string `json:"id_card_name,omitempty" v:"max-length:30" dc:"身份证姓名"`
	// IdCardGender   *uint8  `json:"id_card_gender,omitempty" v:"in:0,1,2" dc:"身份证性别：0未设置 1男 2女"`
	// IdCardBirthday *string `json:"id_card_birthday,omitempty" v:"date-format:Y-m-d" dc:"身份证生日"`
	// IdCardAddress  *string `json:"id_card_address,omitempty" v:"max-length:120" dc:"身份证地址"`
	RoleIdArr *[]uint `json:"role_id_arr,omitempty" v:"distinct|foreach|between:1,4294967295" dc:"角色ID"`
	IsStop    *uint8  `json:"is_stop,omitempty" v:"in:0,1" dc:"停用：0否 1是"`
}

type AdminCreateReq struct {
	g.Meta `path:"/admin/create" method:"post" tags:"平台后台/权限管理/管理员" sm:"新增"`
	api.CommonPlatformHeaderReq
	AdminCreateData
}

/*--------新增 结束--------*/

/*--------修改 开始--------*/
type AdminUpdateData struct {
	SceneId *string `json:"scene_id,omitempty" v:"max-length:15" dc:"场景ID"`
	RelId   *uint   `json:"rel_id,omitempty" v:"between:0,4294967295" dc:"关联ID。根据scene_id对应不同表"`
	// AdminType      *uint8  `json:"admin_type,omitempty" v:"in:0" dc:"类型：0默认"`
	Account *string `json:"account,omitempty" v:"max-length:20|regex:^[\\p{L}][\\p{L}\\p{N}_]{3,}$" dc:"账号"`
	Phone   *string `json:"phone,omitempty" v:"max-length:20|phone" dc:"手机"`
	Email   *string `json:"email,omitempty" v:"max-length:60|email" dc:"邮箱"`
	// AuthType       *uint8  `json:"auth_type,omitempty" v:"in:0,1" dc:"授权类型：0无 1微信"`
	// Openid         *string `json:"openid,omitempty" v:"max-length:60" dc:"openid"`
	// Unionid        *string `json:"unionid,omitempty" v:"max-length:60" dc:"unionid"`
	Nickname *string `json:"nickname,omitempty" v:"max-length:30" dc:"昵称"`
	Avatar   *string `json:"avatar,omitempty" v:"max-length:200|url" dc:"头像"`
	Gender   *uint8  `json:"gender,omitempty" v:"in:0,1,2" dc:"性别：0未设置 1男 2女"`
	Birthday *string `json:"birthday,omitempty" v:"date-format:Y-m-d" dc:"生日"`
	Address  *string `json:"address,omitempty" v:"max-length:120" dc:"地址"`
	// IsSuper        *uint8  `json:"is_super,omitempty" v:"in:0,1" dc:"超管：0否 1是"`
	Password *string `json:"password,omitempty" v:"size:32" dc:"密码。md5保存"`
	// IdCardNo       *string `json:"id_card_no,omitempty" v:"max-length:30" dc:"身份证号码"`
	// IdCardName     *string `json:"id_card_name,omitempty" v:"max-length:30" dc:"身份证姓名"`
	// IdCardGender   *uint8  `json:"id_card_gender,omitempty" v:"in:0,1,2" dc:"身份证性别：0未设置 1男 2女"`
	// IdCardBirthday *string `json:"id_card_birthday,omitempty" v:"date-format:Y-m-d" dc:"身份证生日"`
	// IdCardAddress  *string `json:"id_card_address,omitempty" v:"max-length:120" dc:"身份证地址"`
	RoleIdArr *[]uint `json:"role_id_arr,omitempty" v:"distinct|foreach|between:1,4294967295" dc:"角色ID"`
	IsStop    *uint8  `json:"is_stop,omitempty" v:"in:0,1" dc:"停用：0否 1是"`
}

type AdminUpdateReq struct {
	g.Meta `path:"/admin/update" method:"post" tags:"平台后台/权限管理/管理员" sm:"修改"`
	api.CommonPlatformHeaderReq
	Filter AdminFilter `json:"filter" dc:"过滤条件"`
	AdminUpdateData
}

/*--------修改 结束--------*/

/*--------删除 开始--------*/
type AdminDeleteReq struct {
	g.Meta `path:"/admin/del" method:"post" tags:"平台后台/权限管理/管理员" sm:"删除"`
	api.CommonPlatformHeaderReq
	Filter AdminFilter `json:"filter" dc:"过滤条件"`
}

/*--------删除 结束--------*/
