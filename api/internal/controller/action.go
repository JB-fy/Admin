package controller

import (
	"api/api"
	"api/internal/consts"
	daoAdmin "api/internal/dao/admin"
	daoAuth "api/internal/dao/auth"
	"api/internal/utils/jbctx"
	"context"

	"github.com/gogf/gf/v2/util/gconv"
)

type Action struct{}

func NewAction() *Action {
	return &Action{}
}

// 操作列表
func (controllerThis *Action) List(ctx context.Context, req *api.ActionListReq) (res *api.ActionListRes, err error) {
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
	res = &api.ActionListRes{List: []api.ActionListItem{}}
	gconv.Structs(list.List(), &res.List)
	return
}
