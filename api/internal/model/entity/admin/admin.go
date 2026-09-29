// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package admin

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// Admin is the golang structure for table admin.
type Admin struct {
	CreatedAt *gtime.Time `json:"createdAt" orm:"created_at" ` // 创建时间
	UpdatedAt *gtime.Time `json:"updatedAt" orm:"updated_at" ` // 更新时间
	IsStop    uint        `json:"isStop"    orm:"is_stop"    ` // 停用：0否 1是
	AdminId   uint        `json:"adminId"   orm:"admin_id"   ` // 管理员ID
	SceneId   string      `json:"sceneId"   orm:"scene_id"   ` // 场景ID
	RelId     uint        `json:"relId"     orm:"rel_id"     ` // 关联ID。根据scene_id对应不同表
	AdminType uint        `json:"adminType" orm:"admin_type" ` // 类型：0默认
	Account   string      `json:"account"   orm:"account"    ` // 账号
	Phone     string      `json:"phone"     orm:"phone"      ` // 手机
	Email     string      `json:"email"     orm:"email"      ` // 邮箱
	AuthType  uint        `json:"authType"  orm:"auth_type"  ` // 授权类型：0无 1微信
	Openid    string      `json:"openid"    orm:"openid"     ` // openid
	Unionid   string      `json:"unionid"   orm:"unionid"    ` // unionid
	Nickname  string      `json:"nickname"  orm:"nickname"   ` // 昵称
	Avatar    string      `json:"avatar"    orm:"avatar"     ` // 头像
	Gender    uint        `json:"gender"    orm:"gender"     ` // 性别：0未设置 1男 2女
	Birthday  *gtime.Time `json:"birthday"  orm:"birthday"   ` // 生日
	Address   string      `json:"address"   orm:"address"    ` // 地址
	IsSuper   uint        `json:"isSuper"   orm:"is_super"   ` // 超管：0否 1是
}
