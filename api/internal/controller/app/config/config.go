package config

import (
	apiConfig "api/api/app/config"
	"api/internal/consts"
	daoConfig "api/internal/dao/config"
	"context"

	"github.com/gogf/gf/v2/util/gconv"
)

type Config struct{}

func NewConfig() *Config {
	return &Config{}
}

// 获取
func (controllerThis *Config) Get(ctx context.Context, req *apiConfig.ConfigGetReq) (res *apiConfig.ConfigGetRes, err error) {
	config, err := daoConfig.Config.GetPluck(ctx, consts.SCENE_ID_PLATFORM, 0, *req.ConfigKeyArr...)
	if err != nil {
		return
	}

	res = &apiConfig.ConfigGetRes{}
	gconv.Struct(config.Map(), &res.Config)
	return
}
