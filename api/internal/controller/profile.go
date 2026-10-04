package controller

import (
	"api/api"
	"api/internal/cache"
	"api/internal/consts"
	daoAdmin "api/internal/dao/admin"
	daoAuth "api/internal/dao/auth"
	"api/internal/service"
	"api/internal/utils"
	id_card "api/internal/utils/id-card"
	"api/internal/utils/jbctx"
	"context"

	"github.com/gogf/gf/v2/crypto/gmd5"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/util/gconv"
)

type Profile struct{}

func NewProfile() *Profile {
	return &Profile{}
}

// 个人信息
func (controllerThis *Profile) Info(ctx context.Context, req *api.ProfileInfoReq) (res *api.ProfileInfoRes, err error) {
	loginInfo := jbctx.GetLoginInfo(ctx)
	res = &api.ProfileInfoRes{}
	gconv.Struct(loginInfo.Map(), &res.Info)
	return
}

// 修改个人信息
func (controllerThis *Profile) Update(ctx context.Context, req *api.ProfileUpdateReq) (res *api.CommonNoDataRes, err error) {
	/**--------参数处理 开始--------**/
	data := gconv.Map(req.ProfileUpdateData, gconv.MapOption{Deep: true, OmitEmpty: true})

	loginInfo := jbctx.GetLoginInfo(ctx)
	if req.Phone != nil && *req.Phone != `` {
		data[daoAdmin.Admin.Columns().Phone] = daoAdmin.Admin.JoinLoginName(loginInfo[daoAdmin.Admin.Columns().RelId].Uint(), loginInfo[daoAdmin.Admin.Columns().IsSuper].Uint8(), *req.Phone)
	}
	if req.Email != nil && *req.Email != `` {
		data[daoAdmin.Admin.Columns().Email] = daoAdmin.Admin.JoinLoginName(loginInfo[daoAdmin.Admin.Columns().RelId].Uint(), loginInfo[daoAdmin.Admin.Columns().IsSuper].Uint8(), *req.Email)
	}
	if req.Account != nil && *req.Account != `` {
		data[daoAdmin.Admin.Columns().Account] = daoAdmin.Admin.JoinLoginName(loginInfo[daoAdmin.Admin.Columns().RelId].Uint(), loginInfo[daoAdmin.Admin.Columns().IsSuper].Uint8(), *req.Account)
	}
	var isGetPrivacy bool
	var privacyInfo gdb.Record
	initPrivacyInfo := func() {
		if !isGetPrivacy {
			isGetPrivacy = true
			privacyInfo, _ = daoAdmin.Privacy.CtxDaoModel(ctx).FilterPri(loginInfo[consts.CTX_LOGIN_ID_NAME]).Fields(daoAdmin.Privacy.Columns().Password, daoAdmin.Privacy.Columns().Salt).One()
		}
	}
	for k, v := range data {
		switch k {
		/* case `account`: //前端太懒，可能把个人信息全部传回来，导致account有值，故不能用required-with:Account直接验证
		if gconv.String(v) != loginInfo[daoAdmin.Admin.Columns().Account].String() && g.Validator().Rules(`required`).Data(req.PasswordToCheck).Run(ctx) != nil {
			err = utils.NewErrorCode(ctx, 89999999, ``)
			return
		} */
		case `password`:
			if g.Validator().Rules(`required`).Data(req.PasswordToCheck).Run(ctx) != nil && g.Validator().Rules(`required`).Data(req.SmsCodeToPassword).Run(ctx) != nil && g.Validator().Rules(`required`).Data(req.EmailCodeToPassword).Run(ctx) != nil {
				err = utils.NewErrorCode(ctx, 89999999, ``)
				return
			}
		case `password_to_check`:
			delete(data, k)
			initPrivacyInfo()
			if privacyInfo[daoAdmin.Privacy.Columns().Password].String() == `` {
				err = utils.NewErrorCode(ctx, 39990004, ``)
				return
			}
			if gmd5.MustEncrypt(gconv.String(v)+privacyInfo[daoAdmin.Privacy.Columns().Salt].String()) != privacyInfo[daoAdmin.Privacy.Columns().Password].String() {
				err = utils.NewErrorCode(ctx, 39990003, ``)
				return
			}
		case `sms_code_to_password`:
			delete(data, k)
			phone := loginInfo[daoAdmin.Admin.Columns().Phone].String()
			if phone == `` {
				err = utils.NewErrorCode(ctx, 39991003, ``)
				return
			}
			code, _ := cache.Code.Get(ctx, jbctx.GetSceneId(ctx).String(), loginInfo[daoAdmin.Admin.Columns().AdminType].Uint8(), phone, 3) //场景：3密码修改(手机)
			if code == `` || code != gconv.String(v) {
				err = utils.NewErrorCode(ctx, 39991999, ``)
				return
			}
		case `sms_code_to_bind_phone`:
			delete(data, k)
			if req.Phone == nil {
				continue
			}
			if loginInfo[daoAdmin.Admin.Columns().Phone].String() != `` {
				err = utils.NewErrorCode(ctx, 39991001, ``)
				return
			}
			code, _ := cache.Code.Get(ctx, jbctx.GetSceneId(ctx).String(), loginInfo[daoAdmin.Admin.Columns().AdminType].Uint8(), *req.Phone, 4) //场景：4绑定(手机)
			if code == `` || code != gconv.String(v) {
				err = utils.NewErrorCode(ctx, 39991999, ``)
				return
			}
		case `sms_code_to_unbing_phone`:
			delete(data, k)
			phone := loginInfo[daoAdmin.Admin.Columns().Phone].String()
			if phone == `` {
				err = utils.NewErrorCode(ctx, 39991003, ``)
				return
			}
			code, _ := cache.Code.Get(ctx, jbctx.GetSceneId(ctx).String(), loginInfo[daoAdmin.Admin.Columns().AdminType].Uint8(), phone, 5) //场景：5解绑(手机)
			if code == `` || code != gconv.String(v) {
				err = utils.NewErrorCode(ctx, 39991999, ``)
				return
			}
			data[daoAdmin.Admin.Columns().Phone] = nil
		case `email_code_to_password`:
			delete(data, k)
			email := loginInfo[daoAdmin.Admin.Columns().Email].String()
			if email == `` {
				err = utils.NewErrorCode(ctx, 39991013, ``)
				return
			}
			code, _ := cache.Code.Get(ctx, jbctx.GetSceneId(ctx).String(), loginInfo[daoAdmin.Admin.Columns().AdminType].Uint8(), email, 13) //场景：13密码修改(邮箱)
			if code == `` || code != gconv.String(v) {
				err = utils.NewErrorCode(ctx, 39991999, ``)
				return
			}
		case `email_code_to_bind_email`:
			delete(data, k)
			if req.Email == nil {
				continue
			}
			if loginInfo[daoAdmin.Admin.Columns().Email].String() != `` {
				err = utils.NewErrorCode(ctx, 39991011, ``)
				return
			}
			code, _ := cache.Code.Get(ctx, jbctx.GetSceneId(ctx).String(), loginInfo[daoAdmin.Admin.Columns().AdminType].Uint8(), *req.Email, 14) //场景：14绑定(邮箱)
			if code == `` || code != gconv.String(v) {
				err = utils.NewErrorCode(ctx, 39991999, ``)
				return
			}
		case `email_code_to_unbing_email`:
			delete(data, k)
			email := loginInfo[daoAdmin.Admin.Columns().Email].String()
			if email == `` {
				err = utils.NewErrorCode(ctx, 39991013, ``)
				return
			}
			code, _ := cache.Code.Get(ctx, jbctx.GetSceneId(ctx).String(), loginInfo[daoAdmin.Admin.Columns().AdminType].Uint8(), email, 15) //场景：15解绑(邮箱)
			if code == `` || code != gconv.String(v) {
				err = utils.NewErrorCode(ctx, 39991999, ``)
				return
			}
			data[daoAdmin.Admin.Columns().Email] = nil
		case `id_card_no`:
			initPrivacyInfo()
			if privacyInfo[daoAdmin.Privacy.Columns().IdCardNo].String() != `` {
				err = utils.NewErrorCode(ctx, 39992000, ``)
				return
			}

			idCardInfo, errTmp := id_card.NewHandler(ctx).Auth(gconv.String(data[`id_card_name`]), gconv.String(data[`id_card_no`]))
			if errTmp != nil {
				err = errTmp
				return
			}
			if idCardInfo.Gender != 0 {
				data[daoAdmin.Privacy.Columns().IdCardGender] = idCardInfo.Gender
				if loginInfo[daoAdmin.Admin.Columns().Gender].Uint() == 0 {
					data[daoAdmin.Admin.Columns().Gender] = idCardInfo.Gender
				}
			}
			if !idCardInfo.Birthday.IsZero() {
				data[daoAdmin.Privacy.Columns().IdCardBirthday] = idCardInfo.Birthday
				if loginInfo[daoAdmin.Admin.Columns().Birthday].GTime().IsZero() {
					data[daoAdmin.Admin.Columns().Birthday] = idCardInfo.Birthday
				}
			}
			if idCardInfo.Address != `` {
				data[daoAdmin.Privacy.Columns().IdCardAddress] = idCardInfo.Address
				if loginInfo[daoAdmin.Admin.Columns().Address].String() == `` {
					data[daoAdmin.Admin.Columns().Address] = idCardInfo.Address
				}
			}
		}
	}
	if len(data) == 0 {
		err = utils.NewErrorCode(ctx, 89999999, ``)
		return
	}

	filter := map[string]any{`id`: loginInfo[consts.CTX_LOGIN_ID_NAME]}
	/**--------参数处理 结束--------**/

	_, err = service.Admin().Update(ctx, filter, data)
	return
}

// 菜单列表（树状）
func (controllerThis *Profile) MenuTree(ctx context.Context, req *api.ProfileMenuTreeReq) (res *api.ProfileMenuTreeRes, err error) {
	loginInfo := jbctx.GetLoginInfo(ctx)
	/* // 表数据很小，无需这样做，且会导致数据修改无法立即生效。确实需要减轻数据库压力时可以使用
	var list gdb.Result
	if sceneId := jbctx.GetSceneId(ctx).String(); sceneId == consts.SCENE_ID_PLATFORM && loginInfo[daoAdmin.Admin.Columns().IsSuper].Uint8() == 1 {
		list, err = daoAuth.Menu.CacheGetListOfNoStop(ctx, sceneId)
	} else {
		list, err = daoAuth.Menu.CacheGetListOfSelf(ctx, sceneId, loginInfo[consts.CTX_LOGIN_ID_NAME])
	} */
	field := []string{`id`, `label`, `tree`, `show_menu`}
	filter := map[string]any{
		`self_menu`: map[string]any{
			`scene_id`: jbctx.GetSceneId(ctx),
			`login_id`: loginInfo[consts.CTX_LOGIN_ID_NAME],
			`is_super`: loginInfo[daoAdmin.Admin.Columns().IsSuper].Uint8(),
		},
	}
	list, err := daoAuth.Menu.CtxDaoModel(ctx).Filters(filter).Fields(field...).ListPri()
	if err != nil {
		return
	}
	tree := utils.Tree(list.List(), 0, daoAuth.Menu.Columns().MenuId, daoAuth.Menu.Columns().Pid)

	res = &api.ProfileMenuTreeRes{Tree: []api.ProfileMenuInfo{}}
	gconv.Structs(tree, &res.Tree)
	return
}

// 操作列表
func (controllerThis *Profile) ActionList(ctx context.Context, req *api.ProfileActionListReq) (res *api.ProfileActionListRes, err error) {
	loginInfo := jbctx.GetLoginInfo(ctx)
	/* // 表数据很小，无需这样做，且会导致数据修改无法立即生效。确实需要减轻数据库压力时可以使用
	var list gdb.Result
	if sceneId := jbctx.GetSceneId(ctx).String(); sceneId == consts.SCENE_ID_PLATFORM && loginInfo[daoAdmin.Admin.Columns().IsSuper].Uint8() == 1 {
		list, err = daoAuth.Action.CacheGetListOfNoStop(ctx, sceneId)
	} else {
		list, err = daoAuth.Action.CacheGetListOfSelf(ctx, sceneId, loginInfo[consts.CTX_LOGIN_ID_NAME])
	} */
	field := []string{`id`, `label`}
	filter := map[string]any{
		`self_action`: map[string]any{
			`scene_id`: jbctx.GetSceneId(ctx),
			`login_id`: loginInfo[consts.CTX_LOGIN_ID_NAME],
			`is_super`: loginInfo[daoAdmin.Admin.Columns().IsSuper].Uint8(),
		},
	}
	list, err := daoAuth.Action.CtxDaoModel(ctx).Filters(filter).Fields(field...).ListPri()
	if err != nil {
		return
	}
	res = &api.ProfileActionListRes{List: []api.ProfileActionInfo{}}
	gconv.Structs(list.List(), &res.List)
	return
}
