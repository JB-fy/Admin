package admin

import (
	"api/api"
	apiAdmin "api/api/org/admin"
	daoAdmin "api/internal/dao/admin"
	daoAuth "api/internal/dao/auth"
	"api/internal/service"
	"api/internal/utils"
	"api/internal/utils/jbctx"
	"context"
	"slices"

	"github.com/gogf/gf/v2/container/gset"
	"github.com/gogf/gf/v2/util/gconv"
)

type Admin struct {
	defaultFieldOfList []string
	defaultFieldOfInfo []string
	allowField         []string
	noAuthField        []string
}

func NewAdmin() *Admin {
	field := slices.Clone(append(daoAdmin.Admin.ColumnArr(), `id`, `label`, daoAdmin.Privacy.Columns().IdCardNo, daoAdmin.Privacy.Columns().IdCardName, daoAdmin.Privacy.Columns().IdCardGender, daoAdmin.Privacy.Columns().IdCardBirthday, daoAdmin.Privacy.Columns().IdCardAddress))
	appendFieldOfList := []string{ /* daoAuth.Scene.Columns().SceneName */ }
	appendFieldOfInfo := []string{`role_id_arr`}
	return &Admin{
		defaultFieldOfList: slices.Clone(append(field, appendFieldOfList...)),
		defaultFieldOfInfo: slices.Clone(append(field, appendFieldOfInfo...)),
		allowField:         slices.Clone(append(field, gset.NewStrSetFrom(slices.Concat(appendFieldOfList, appendFieldOfInfo)).Slice()...)),
		noAuthField:        []string{`id`, `label`},
	}
}

// 列表
func (controllerThis *Admin) List(ctx context.Context, req *apiAdmin.AdminListReq) (res *apiAdmin.AdminListRes, err error) {
	/**--------参数处理 开始--------**/
	filter := gconv.Map(req.Filter, gconv.MapOption{Deep: true, OmitEmpty: true})
	if filter == nil {
		filter = map[string]any{}
	}

	var field []string
	if len(req.Field) > 0 {
		field = gset.NewStrSetFrom(req.Field).Intersect(gset.NewStrSetFrom(controllerThis.allowField)).Slice()
	}
	if len(field) == 0 {
		field = controllerThis.defaultFieldOfList
	}

	loginInfo := jbctx.GetLoginInfo(ctx)
	filter[daoAdmin.Admin.Columns().SceneId] = loginInfo[daoAdmin.Admin.Columns().SceneId]
	filter[daoAdmin.Admin.Columns().RelId] = loginInfo[daoAdmin.Admin.Columns().RelId]
	/**--------参数处理 结束--------**/

	/**--------权限验证 开始--------**/
	isAuth, _ := daoAuth.Action.CheckAuth(ctx, jbctx.GetLoginInfo(ctx), `adminRead`)
	if !isAuth {
		field = controllerThis.noAuthField
	}
	/**--------权限验证 结束--------**/

	daoModelThis := daoAdmin.Admin.CtxDaoModel(ctx).Filters(filter)
	count, err := daoModelThis.CountPri()
	if err != nil {
		return
	}
	list, err := daoModelThis.Fields(field...).Order(req.Sort).Page(req.Page, req.Limit).ListPri()
	if err != nil {
		return
	}

	res = &apiAdmin.AdminListRes{Count: count, List: []apiAdmin.AdminInfo{}}
	gconv.Structs(list.List(), &res.List)
	return
}

// 详情
func (controllerThis *Admin) Info(ctx context.Context, req *apiAdmin.AdminInfoReq) (res *apiAdmin.AdminInfoRes, err error) {
	/**--------参数处理 开始--------**/
	var field []string
	if len(req.Field) > 0 {
		field = gset.NewStrSetFrom(req.Field).Intersect(gset.NewStrSetFrom(controllerThis.allowField)).Slice()
	}
	if len(field) == 0 {
		field = controllerThis.defaultFieldOfInfo
	}
	filter := map[string]any{`id`: req.Id}

	loginInfo := jbctx.GetLoginInfo(ctx)
	filter[daoAdmin.Admin.Columns().SceneId] = loginInfo[daoAdmin.Admin.Columns().SceneId]
	filter[daoAdmin.Admin.Columns().RelId] = loginInfo[daoAdmin.Admin.Columns().RelId]
	/**--------参数处理 结束--------**/

	/**--------权限验证 开始--------**/
	_, err = daoAuth.Action.CheckAuth(ctx, jbctx.GetLoginInfo(ctx), `adminRead`)
	if err != nil {
		return
	}
	/**--------权限验证 结束--------**/

	info, err := daoAdmin.Admin.CtxDaoModel(ctx).Filters(filter).Fields(field...).InfoPri()
	if err != nil {
		return
	}
	if info.IsEmpty() {
		err = utils.NewErrorCode(ctx, 29999998, ``)
		return
	}

	res = &apiAdmin.AdminInfoRes{}
	gconv.Struct(info.Map(), &res.Info)
	return
}

// 新增
func (controllerThis *Admin) Create(ctx context.Context, req *apiAdmin.AdminCreateReq) (res *api.CommonCreateRes, err error) {
	/**--------参数处理 开始--------**/
	data := gconv.Map(req.AdminCreateData, gconv.MapOption{Deep: true, OmitEmpty: true})

	loginInfo := jbctx.GetLoginInfo(ctx)
	data[daoAdmin.Admin.Columns().SceneId] = loginInfo[daoAdmin.Admin.Columns().SceneId]
	data[daoAdmin.Admin.Columns().RelId] = loginInfo[daoAdmin.Admin.Columns().RelId]
	isSuper := uint8(0) //不允许创建机构超级管理员
	data[daoAdmin.Admin.Columns().IsSuper] = isSuper
	if req.Phone != nil && *req.Phone != `` {
		data[daoAdmin.Admin.Columns().Phone] = daoAdmin.Admin.JoinLoginName(loginInfo[daoAdmin.Admin.Columns().RelId].Uint(), isSuper, *req.Phone)
	}
	if req.Email != nil && *req.Email != `` {
		data[daoAdmin.Admin.Columns().Email] = daoAdmin.Admin.JoinLoginName(loginInfo[daoAdmin.Admin.Columns().RelId].Uint(), isSuper, *req.Email)
	}
	if req.Account != nil && *req.Account != `` {
		data[daoAdmin.Admin.Columns().Account] = daoAdmin.Admin.JoinLoginName(loginInfo[daoAdmin.Admin.Columns().RelId].Uint(), isSuper, *req.Account)
	}
	data[`rel_id_of_role`] = loginInfo[daoAdmin.Admin.Columns().RelId] //logic层用于验证role_id_arr是否合法
	/**--------参数处理 结束--------**/

	/**--------权限验证 开始--------**/
	_, err = daoAuth.Action.CheckAuth(ctx, jbctx.GetLoginInfo(ctx), `adminCreate`)
	if err != nil {
		return
	}
	/**--------权限验证 结束--------**/

	id, err := service.Admin().Create(ctx, data)
	if err != nil {
		return
	}
	res = &api.CommonCreateRes{Id: id}
	return
}

// 修改
func (controllerThis *Admin) Update(ctx context.Context, req *apiAdmin.AdminUpdateReq) (res *api.CommonNoDataRes, err error) {
	/**--------参数处理 开始--------**/
	filter := gconv.Map(req.Filter, gconv.MapOption{Deep: true, OmitEmpty: true})
	data := gconv.Map(req.AdminUpdateData, gconv.MapOption{Deep: true, OmitEmpty: true})
	if len(filter) == 0 || len(data) == 0 {
		err = utils.NewErrorCode(ctx, 89999999, ``)
		return
	}

	loginInfo := jbctx.GetLoginInfo(ctx)
	filter[daoAdmin.Admin.Columns().SceneId] = loginInfo[daoAdmin.Admin.Columns().SceneId]
	filter[daoAdmin.Admin.Columns().RelId] = loginInfo[daoAdmin.Admin.Columns().RelId]
	isSuper := uint8(0) //不允许修改机构超级管理员
	filter[daoAdmin.Admin.Columns().IsSuper] = isSuper
	if req.Phone != nil && *req.Phone != `` {
		data[daoAdmin.Admin.Columns().Phone] = daoAdmin.Admin.JoinLoginName(loginInfo[daoAdmin.Admin.Columns().RelId].Uint(), isSuper, *req.Phone)
	}
	if req.Email != nil && *req.Email != `` {
		data[daoAdmin.Admin.Columns().Email] = daoAdmin.Admin.JoinLoginName(loginInfo[daoAdmin.Admin.Columns().RelId].Uint(), isSuper, *req.Email)
	}
	if req.Account != nil && *req.Account != `` {
		data[daoAdmin.Admin.Columns().Account] = daoAdmin.Admin.JoinLoginName(loginInfo[daoAdmin.Admin.Columns().RelId].Uint(), isSuper, *req.Account)
	}
	data[`rel_id_of_role`] = loginInfo[daoAdmin.Admin.Columns().RelId] //logic层用于验证role_id_arr是否合法
	/**--------参数处理 结束--------**/

	/**--------权限验证 开始--------**/
	_, err = daoAuth.Action.CheckAuth(ctx, jbctx.GetLoginInfo(ctx), `adminUpdate`)
	if err != nil {
		return
	}
	/**--------权限验证 结束--------**/

	_, err = service.Admin().Update(ctx, filter, data)
	return
}

// 删除
func (controllerThis *Admin) Delete(ctx context.Context, req *apiAdmin.AdminDeleteReq) (res *api.CommonNoDataRes, err error) {
	/**--------参数处理 开始--------**/
	filter := gconv.Map(req.Filter, gconv.MapOption{Deep: true, OmitEmpty: true})
	if len(filter) == 0 {
		err = utils.NewErrorCode(ctx, 89999999, ``)
		return
	}

	loginInfo := jbctx.GetLoginInfo(ctx)
	filter[daoAdmin.Admin.Columns().SceneId] = loginInfo[daoAdmin.Admin.Columns().SceneId]
	filter[daoAdmin.Admin.Columns().RelId] = loginInfo[daoAdmin.Admin.Columns().RelId]
	filter[daoAdmin.Admin.Columns().IsSuper] = 0 //不允许删除机构超级管理员
	/**--------参数处理 结束--------**/

	/**--------权限验证 开始--------**/
	_, err = daoAuth.Action.CheckAuth(ctx, jbctx.GetLoginInfo(ctx), `adminDelete`)
	if err != nil {
		return
	}
	/**--------权限验证 结束--------**/

	_, err = service.Admin().Delete(ctx, filter)
	return
}
