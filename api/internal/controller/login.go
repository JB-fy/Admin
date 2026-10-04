package controller

import (
	"api/api"
	"api/internal/cache"
	"api/internal/consts"
	daoAdmin "api/internal/dao/admin"
	daoConfig "api/internal/dao/config"
	daoOrg "api/internal/dao/org"
	"api/internal/utils"
	"api/internal/utils/jbctx"
	one_click "api/internal/utils/one-click"
	"api/internal/utils/token"
	"context"
	"slices"
	"strings"
	"time"

	"github.com/gogf/gf/v2/crypto/gmd5"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/util/gconv"
	"github.com/gogf/gf/v2/util/grand"
)

type Login struct{}

func NewLogin() *Login {
	return &Login{}
}

// 获取密码盐
func (controllerThis *Login) Salt(ctx context.Context, req *api.LoginSaltReq) (res *api.CommonSaltRes, err error) {
	loginName := daoAdmin.Admin.GetLoginName(req.LoginName)
	sceneId := jbctx.GetSceneId(ctx).String()
	filter := g.Map{daoAdmin.Admin.Columns().SceneId: sceneId, daoAdmin.Admin.Columns().AdminType: req.AdminType}
	if g.Validator().Rules(`phone`).Data(loginName).Run(ctx) == nil {
		filter[daoAdmin.Admin.Columns().Phone] = req.LoginName
	} else if g.Validator().Rules(`email`).Data(loginName).Run(ctx) == nil {
		filter[daoAdmin.Admin.Columns().Email] = req.LoginName
	} else if g.Validator().Rules(`regex:^[\p{L}][\p{L}\p{N}_]{3,}$`).Data(loginName).Run(ctx) == nil {
		filter[daoAdmin.Admin.Columns().Account] = req.LoginName
	} else {
		err = utils.NewErrorCode(ctx, 89990000, ``)
		return
	}

	info, _ := daoAdmin.Admin.CtxDaoModel(ctx).Filters(filter).One()
	if info.IsEmpty() {
		err = utils.NewErrorCode(ctx, 39990000, ``)
		return
	}
	if info[daoAdmin.Admin.Columns().IsStop].Uint8() == 1 {
		err = utils.NewErrorCode(ctx, 39990002, ``)
		return
	}

	saltStatic, _ := daoAdmin.Privacy.CtxDaoModel(ctx).FilterPri(info[daoAdmin.Privacy.Columns().AdminId]).ValueStr(daoAdmin.Privacy.Columns().Salt)
	if saltStatic == `` {
		err = utils.NewErrorCode(ctx, 39990004, ``)
		return
	}
	saltDynamic := grand.S(8)
	err = cache.Salt.Set(ctx, sceneId, req.AdminType, req.LoginName, saltDynamic, 5*time.Second)
	if err != nil {
		return
	}
	res = &api.CommonSaltRes{SaltStatic: saltStatic, SaltDynamic: saltDynamic}
	return
}

// 登录
func (controllerThis *Login) Login(ctx context.Context, req *api.LoginLoginReq) (res *api.CommonTokenRes, err error) {
	loginName := daoAdmin.Admin.GetLoginName(req.LoginName)
	sceneId := jbctx.GetSceneId(ctx).String()
	filter := g.Map{daoAdmin.Admin.Columns().SceneId: sceneId, daoAdmin.Admin.Columns().AdminType: req.AdminType}
	if g.Validator().Rules(`phone`).Data(loginName).Run(ctx) == nil {
		filter[daoAdmin.Admin.Columns().Phone] = req.LoginName
	} else if g.Validator().Rules(`email`).Data(loginName).Run(ctx) == nil {
		filter[daoAdmin.Admin.Columns().Email] = req.LoginName
	} else if g.Validator().Rules(`regex:^[\p{L}][\p{L}\p{N}_]{3,}$`).Data(loginName).Run(ctx) == nil {
		filter[daoAdmin.Admin.Columns().Account] = req.LoginName
	} else {
		err = utils.NewErrorCode(ctx, 89990000, ``)
		return
	}

	info, _ := daoAdmin.Admin.CtxDaoModel(ctx).Filters(filter).One()
	if info.IsEmpty() {
		err = utils.NewErrorCode(ctx, 39990000, ``)
		return
	}
	if info[daoAdmin.Admin.Columns().IsStop].Uint8() == 1 {
		err = utils.NewErrorCode(ctx, 39990002, ``)
		return
	}

	if req.Password != `` { //密码
		password, _ := daoAdmin.Privacy.CtxDaoModel(ctx).FilterPri(info[daoAdmin.Privacy.Columns().AdminId]).ValueStr(daoAdmin.Privacy.Columns().Password)
		if password == `` {
			err = utils.NewErrorCode(ctx, 39990004, ``)
			return
		}
		salt, _ := cache.Salt.Get(ctx, sceneId, req.AdminType, req.LoginName)
		if salt == `` || gmd5.MustEncrypt(password+salt) != req.Password {
			err = utils.NewErrorCode(ctx, 39990001, ``)
			return
		}
	} else if req.SmsCode != `` { //短信验证码
		phone := info[daoAdmin.Admin.Columns().Phone].String()
		if phone == `` {
			err = utils.NewErrorCode(ctx, 39991003, ``)
			return
		}
		code, _ := cache.Code.Get(ctx, sceneId, req.AdminType, phone, 0) //场景：0登录(手机)
		if code == `` || code != req.SmsCode {
			err = utils.NewErrorCode(ctx, 39991999, ``)
			return
		}
	} else if req.EmailCode != `` { //邮箱验证码
		email := info[daoAdmin.Admin.Columns().Email].String()
		if email == `` {
			err = utils.NewErrorCode(ctx, 39991013, ``)
			return
		}
		code, _ := cache.Code.Get(ctx, sceneId, req.AdminType, email, 10) //场景：10登录(邮箱)
		if code == `` || code != req.EmailCode {
			err = utils.NewErrorCode(ctx, 39991999, ``)
			return
		}
	}

	token, err := token.NewHandler(ctx).Create(info[daoAdmin.Admin.Columns().AdminId].String(), nil)
	if err != nil {
		return
	}

	res = &api.CommonTokenRes{Token: token}
	return
}

// 注册
func (controllerThis *Login) Register(ctx context.Context, req *api.LoginRegisterReq) (res *api.CommonTokenRes, err error) {
	sceneId := jbctx.GetSceneId(ctx).String()
	data := g.Map{daoAdmin.Admin.Columns().SceneId: sceneId, daoAdmin.Admin.Columns().AdminType: req.AdminType}
	if req.Phone != `` {
		if code, _ := cache.Code.Get(ctx, sceneId, req.AdminType, req.Phone, 1); code == `` || code != req.SmsCode { //场景：1注册(手机)
			err = utils.NewErrorCode(ctx, 39991999, ``)
			return
		}
		if count, _ := daoAdmin.Admin.CtxDaoModel(ctx).Filters(map[string]any{daoAdmin.Admin.Columns().SceneId: sceneId, daoAdmin.Admin.Columns().AdminType: req.AdminType, daoAdmin.Admin.Columns().Phone: req.Phone}).Count(); count > 0 {
			err = utils.NewErrorCode(ctx, 39991000, ``)
			return
		}
		data[daoAdmin.Admin.Columns().Phone] = req.Phone
		data[daoAdmin.Admin.Columns().Nickname] = req.Phone[:3] + strings.Repeat(`*`, len(req.Phone)-7) + req.Phone[len(req.Phone)-4:]
	}
	if req.Email != `` {
		if code, _ := cache.Code.Get(ctx, sceneId, req.AdminType, req.Email, 11); code == `` || code != req.EmailCode { //场景：11注册(邮箱)
			err = utils.NewErrorCode(ctx, 39991999, ``)
			return
		}
		if count, _ := daoAdmin.Admin.CtxDaoModel(ctx).Filters(map[string]any{daoAdmin.Admin.Columns().SceneId: sceneId, daoAdmin.Admin.Columns().AdminType: req.AdminType, daoAdmin.Admin.Columns().Email: req.Email}).Count(); count > 0 {
			err = utils.NewErrorCode(ctx, 39991010, ``)
			return
		}
		data[daoAdmin.Admin.Columns().Email] = req.Email
		data[daoAdmin.Admin.Columns().Nickname], _, _ = strings.Cut(req.Email, `@`)
	}
	if req.Account != `` {
		if count, _ := daoAdmin.Admin.CtxDaoModel(ctx).Filters(map[string]any{daoAdmin.Admin.Columns().SceneId: sceneId, daoAdmin.Admin.Columns().AdminType: req.AdminType, daoAdmin.Admin.Columns().Account: req.Account}).Count(); count > 0 {
			err = utils.NewErrorCode(ctx, 39991020, ``)
			return
		}
		data[daoAdmin.Admin.Columns().Account] = req.Account
		accountRune := []rune(req.Account)
		accountRuneLen := len(accountRune)
		data[daoAdmin.Admin.Columns().Nickname] = string(accountRune[:1]) + strings.Repeat(`*`, accountRuneLen-2) + string(accountRune[accountRuneLen-1:])
	}
	if req.Password != `` {
		data[daoAdmin.Privacy.Columns().Password] = req.Password
	}

	adminId, err := controllerThis.register(ctx, sceneId, req.AdminType, data)
	if err != nil {
		return
	}

	token, err := token.NewHandler(ctx).Create(gconv.String(adminId), nil)
	if err != nil {
		return
	}

	res = &api.CommonTokenRes{Token: token}
	return
}

// 密码找回
func (controllerThis *Login) PasswordRecovery(ctx context.Context, req *api.LoginPasswordRecoveryReq) (res *api.CommonNoDataRes, err error) {
	sceneId := jbctx.GetSceneId(ctx).String()
	filter := g.Map{daoAdmin.Admin.Columns().SceneId: sceneId, daoAdmin.Admin.Columns().AdminType: req.AdminType}
	if req.Phone != `` {
		if g.Validator().Rules(`phone`).Data(daoAdmin.Admin.GetLoginName(req.Phone)).Run(ctx) != nil {
			err = utils.NewErrorCode(ctx, 89990000, ``)
			return
		}
		code, _ := cache.Code.Get(ctx, sceneId, req.AdminType, req.Phone, 2) //场景：2密码找回(手机)
		if code == `` || code != req.SmsCode {
			err = utils.NewErrorCode(ctx, 39991999, ``)
			return
		}
		filter[daoAdmin.Admin.Columns().Phone] = req.Phone
	} else if req.Email != `` {
		if g.Validator().Rules(`email`).Data(daoAdmin.Admin.GetLoginName(req.Email)).Run(ctx) != nil {
			err = utils.NewErrorCode(ctx, 89990000, ``)
			return
		}
		code, _ := cache.Code.Get(ctx, sceneId, req.AdminType, req.Email, 12) //场景：12密码找回(邮箱)
		if code == `` || code != req.EmailCode {
			err = utils.NewErrorCode(ctx, 39991999, ``)
			return
		}
		filter[daoAdmin.Admin.Columns().Email] = req.Email
	}

	daoModelOrgAdmin := daoAdmin.Admin.CtxDaoModel(ctx).SetIdArr(filter)
	if len(daoModelOrgAdmin.IdArr) == 0 {
		err = utils.NewErrorCode(ctx, 39990000, ``)
		return
	}
	_, err = daoModelOrgAdmin.HookUpdateOne(daoAdmin.Privacy.Columns().Password, req.Password).Update()
	return
}

// 一键登录前置信息
func (controllerThis *Login) OneClickPreInfo(ctx context.Context, req *api.LoginOneClickPreInfoReq) (res *api.LoginOneClickPreInfoRes, err error) {
	res = &api.LoginOneClickPreInfoRes{}
	switch req.OneClickType {
	case `one_click_of_wx`: //微信
		res.CodeUrlOfWx, err = one_click.NewOneClickOfWx(ctx).CodeUrl(req.RedirectUriOfWx, req.ScopeOfWx, req.ForcePopupOfWx, req.StateOfWx)
	case `one_click_of_yidun`: //易盾
	}
	return
}

// 一键登录
func (controllerThis *Login) OneClick(ctx context.Context, req *api.LoginOneClickReq) (res *api.CommonTokenRes, err error) {
	sceneId := jbctx.GetSceneId(ctx).String()
	filter := g.Map{daoAdmin.Admin.Columns().SceneId: sceneId, daoAdmin.Admin.Columns().AdminType: req.AdminType}
	data := g.Map{daoAdmin.Admin.Columns().SceneId: sceneId, daoAdmin.Admin.Columns().AdminType: req.AdminType}
	switch req.OneClickType {
	case `one_click_of_wx`: //微信
		accessToken, errTmp := one_click.NewOneClickOfWx(ctx).AccessToken(ctx, req.CodeOfWx)
		if errTmp != nil {
			err = errTmp
			return
		}
		filter[daoAdmin.Admin.Columns().AuthType] = 1
		filter[daoAdmin.Admin.Columns().Openid] = accessToken.Openid
		data[daoAdmin.Admin.Columns().AuthType] = 1
		data[daoAdmin.Admin.Columns().Openid] = accessToken.Openid
		if accessToken.Unionid != `` {
			data[daoAdmin.Admin.Columns().Unionid] = accessToken.Unionid
		}
		if slices.Contains([]string{`snsapi_userinfo`, `snsapi_login`}, accessToken.Scope) {
			userInfo, errTmp := one_click.NewOneClickOfWx(ctx).UserInfo(ctx, accessToken.Openid, accessToken.AccessToken)
			if errTmp != nil {
				err = errTmp
				return
			}
			data[daoAdmin.Admin.Columns().Unionid] = userInfo.Unionid
			data[daoAdmin.Admin.Columns().Nickname] = userInfo.Nickname
			data[daoAdmin.Admin.Columns().Gender] = userInfo.Gender
			data[daoAdmin.Admin.Columns().Avatar] = userInfo.Avatar
		}
	case `one_click_of_yidun`: //易盾
		phone, errTmp := one_click.NewOneClickOfYidun(ctx).Check(ctx, req.TokenOfYidun, req.AccessTokenOfYidun)
		if errTmp != nil {
			err = errTmp
			return
		}
		filter[daoAdmin.Admin.Columns().Phone] = phone
		data[daoAdmin.Admin.Columns().Phone] = phone
	}

	adminId, _ := daoAdmin.Admin.CtxDaoModel(ctx).Filters(filter).ValueInt64(daoAdmin.Admin.Columns().AdminId)
	if adminId == 0 {
		adminId, err = controllerThis.register(ctx, sceneId, req.AdminType, data)
		if err != nil { //报错就是并发引起的唯一索引冲突，故再做一次查询。查询不到时继续报错
			if adminId, _ = daoAdmin.Admin.CtxDaoModel(ctx).Filters(filter).ValueInt64(daoAdmin.Admin.Columns().AdminId); adminId == 0 {
				return
			}
		}
	} /* else {
		daoAdmin.Admin.CtxDaoModel(ctx).SetIdArr(filter).HookUpdate(data).Update() //一般情况下用户昵称，性别等字段不会每次登录都随第三方变动
	} */

	token, err := token.NewHandler(ctx).Create(gconv.String(adminId), nil)
	if err != nil {
		return
	}

	res = &api.CommonTokenRes{Token: token}
	return
}

func (controllerThis *Login) register(ctx context.Context, sceneId string, adminType uint8, data map[string]any) (adminId int64, err error) {
	switch sceneId {
	case consts.SCENE_ID_PLATFORM:
		switch adminType {
		case 0: //默认
			data[daoAdmin.Admin.Columns().IsSuper] = 0                                                                          //不允许注册超级管理员
			data[`role_id_arr`] = daoConfig.Config.Get(ctx, consts.SCENE_ID_PLATFORM, 0, `role_id_arr_of_platform_def`).Uints() //默认角色
		default:
			err = utils.NewErrorCode(ctx, 39999995, ``)
			return
		}
		adminId, err = daoAdmin.Admin.CtxDaoModel(ctx).HookInsert(data).InsertAndGetId()
	case consts.SCENE_ID_APP:
		switch adminType {
		case 0: //默认
			data[daoAdmin.Admin.Columns().IsSuper] = 1 //只允许注册超级管理员
			// data[`role_id_arr`] = daoConfig.Config.Get(ctx, consts.SCENE_ID_PLATFORM, 0, `role_id_arr_of_app_def`).Uints() //默认角色
		default:
			err = utils.NewErrorCode(ctx, 39999995, ``)
			return
		}
		adminId, err = daoAdmin.Admin.CtxDaoModel(ctx).HookInsert(data).InsertAndGetId()
	case consts.SCENE_ID_ORG:
		switch adminType {
		case 0: //默认
			data[daoAdmin.Admin.Columns().IsSuper] = 1                                                                     //只允许注册超级管理员
			data[`role_id_arr`] = daoConfig.Config.Get(ctx, consts.SCENE_ID_PLATFORM, 0, `role_id_arr_of_org_def`).Uints() //默认角色
		default:
			err = utils.NewErrorCode(ctx, 39999995, ``)
			return
		}
		orgAdminDaoModel := daoAdmin.Admin.CtxDaoModel(ctx)
		err = orgAdminDaoModel.Transaction(ctx, func(ctx context.Context, tx gdb.TX) (err error) {
			adminId, err = orgAdminDaoModel.ResetNew().TX(tx).HookInsert(data).InsertAndGetId()
			if err != nil {
				return
			}
			orgId, err := daoOrg.Org.CtxDaoModel(ctx).HookInsert(g.Map{daoOrg.Org.Columns().OrgName: data[daoAdmin.Admin.Columns().Nickname]}).InsertAndGetId() //创建机构
			if err != nil {
				return
			}
			_, err = orgAdminDaoModel.ResetNew().TX(tx).SetIdArr(adminId).HookUpdateOne(daoAdmin.Admin.Columns().RelId, orgId).Update() //更新管理员所属机构ID
			return
		})
	default:
		err = utils.NewErrorCode(ctx, 39999998, ``)
		return
	}
	return
}
