package common

import (
	"api/internal/utils/jbredis"
	"context"
	"time"

	"github.com/gogf/gf/v2/util/gconv"
	"github.com/gogf/gf/v2/util/grand"
	"github.com/redis/go-redis/v9"
)

var GetOrSetRedis = getOrSetRedis{}

type getOrSetRedis struct{}

func (cacheThis *getOrSetRedis) cache() redis.UniversalClient {
	return jbredis.DB()
}

func (cacheThis *getOrSetRedis) GetOrSet(ctx context.Context, key string, setFunc func() (value any, notExist bool, err error), ttl time.Duration, numLock, numRead uint8, oneTime time.Duration) (value any, notExist bool, err error) {
	value, notExist, err = GetOrSet.GetOrSet(ctx, key, func() (value any, notExist bool, err error) {
		value, notExist, err = setFunc()
		if notExist || err != nil {
			return
		}
		err = cacheThis.cache().SetEx(ctx, key, value, ttl).Err()
		return
	}, func() (value any, notExist bool, err error) {
		value, err = cacheThis.cache().Get(ctx, key).Result()
		if notExist = err == redis.Nil; notExist {
			err = nil
		}
		return
	}, numLock, numRead, oneTime)
	return
}

func (cacheThis *getOrSetRedis) GetOrSetArr(ctx context.Context, key string, setFunc func() (value []string, notExist bool, err error), ttl time.Duration, numLock, numRead uint8, oneTime time.Duration) (value []string, notExist bool, err error) {
	valueTmp, notExist, err := GetOrSet.GetOrSet(ctx, key, func() (value any, notExist bool, err error) {
		value, notExist, err = setFunc()
		if notExist || err != nil {
			return
		}
		pipe := cacheThis.cache().Pipeline()
		saddCmd := pipe.SAdd(ctx, key, gconv.SliceAny(value)...)
		if ttl > 0 {
			pipe.Expire(ctx, key, ttl)
		}
		if _, err = pipe.Exec(ctx); err != nil {
			return
		}
		err = saddCmd.Err()
		return
	}, func() (value any, notExist bool, err error) {
		value, err = cacheThis.cache().SMembers(ctx, key).Result()
		/* if notExist = err == redis.Nil; notExist {
			err = nil
		} */
		notExist = len(value.([]string)) == 0
		return
	}, numLock, numRead, oneTime)
	value, _ = valueTmp.([]string)
	return
}

func (cacheThis *getOrSetRedis) GetOrSetArrRand(ctx context.Context, key string, setFunc func() (value []string, notExist bool, err error), ttl time.Duration, numLock, numRead uint8, oneTime time.Duration) (value string, notExist bool, err error) {
	valueTmp, notExist, err := GetOrSet.GetOrSet(ctx, key, func() (value any, notExist bool, err error) {
		valueArr, notExist, err := setFunc()
		if notExist || err != nil {
			return
		}
		valueArrLen := len(valueArr)
		if valueArrLen == 0 {
			return
		}
		value = valueArr[grand.Intn(valueArrLen)]
		pipe := cacheThis.cache().Pipeline()
		saddCmd := pipe.SAdd(ctx, key, gconv.SliceAny(valueArr)...)
		if ttl > 0 {
			pipe.Expire(ctx, key, ttl)
		}
		if _, err = pipe.Exec(ctx); err != nil {
			return
		}
		err = saddCmd.Err()
		return
	}, func() (value any, notExist bool, err error) {
		value, err = cacheThis.cache().SRandMember(ctx, key).Result()
		if notExist = err == redis.Nil; notExist {
			err = nil
		}
		return
	}, numLock, numRead, oneTime)
	value, _ = valueTmp.(string)
	return
}

func (cacheThis *getOrSetRedis) Del(ctx context.Context, key string, oneTime time.Duration) (row int64, err error) {
	GetOrSet.Del(ctx, key, func() bool {
		row, err = cacheThis.cache().Del(ctx, key).Result()
		return row > 0
	}, oneTime)
	return
}

func (cacheThis *getOrSetRedis) DelArr(ctx context.Context, key string, valueArr ...any) (int64, error) {
	return cacheThis.cache().SRem(ctx, key, valueArr...).Result()
}
