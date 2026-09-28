// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package admin

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// Privacy is the golang structure of table admin_privacy for DAO operations like Where/Data.
type Privacy struct {
	g.Meta         `orm:"table:admin_privacy, do:true"`
	CreatedAt      *gtime.Time // 创建时间
	UpdatedAt      *gtime.Time // 更新时间
	AdminId        any         // 管理员ID
	Password       any         // 密码。md5保存
	Salt           any         // 密码盐
	IdCardNo       any         // 身份证号码
	IdCardName     any         // 身份证姓名
	IdCardGender   any         // 身份证性别：0未设置 1男 2女
	IdCardBirthday *gtime.Time // 身份证生日
	IdCardAddress  any         // 身份证地址
}
