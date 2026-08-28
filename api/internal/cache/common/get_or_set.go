package common

import (
	"api/internal/consts"
	"api/internal/utils"
	"api/internal/utils/jbredis"
	"context"
	"errors"
	"fmt"
	"runtime/debug"
	"time"

	"github.com/gogf/gf/v2/util/gconv"
	"github.com/patrickmn/go-cache"
	"github.com/redis/go-redis/v9"
	"golang.org/x/sync/singleflight"
)

type getOrSetResult struct {
	value    any
	notExist bool
}

var GetOrSet = getOrSet{goCache: cache.New(0, consts.CACHE_LOCAL_INTERVAL_MINUTE)}

type getOrSet struct {
	goCache *cache.Cache
	sfg     singleflight.Group
}

func (cacheThis *getOrSet) cache() redis.UniversalClient {
	return jbredis.DB()
}

func (cacheThis *getOrSet) keyOfIsSet(key string) string {
	return fmt.Sprintf(consts.CACHE_IS_SET, key)
}

func (cacheThis *getOrSet) keyOfIsDel(key string) string {
	return fmt.Sprintf(consts.CACHE_IS_DEL, key)
}

func (cacheThis *getOrSet) retryInfo(numLock, numRead uint8, oneTime time.Duration) (uint8, uint8, time.Duration, time.Duration) {
	if numLock == 0 {
		numLock = 3
	}
	if numRead == 0 {
		numRead = 5
	}
	if oneTime <= 0 {
		oneTime = 200 * time.Millisecond
	}
	return numLock, numRead, oneTime, time.Duration(numLock*numRead) * oneTime
}

// 依据以下两个时间设置以下3个参数：valFunc运行速度 + 缓存写入到能读取之间的时间
// numLock	获取锁的重试次数。作用：当获取锁的服务器因报错，无法做缓存写入时，允许其它服务器重新获取锁，以保证缓存写入成功
// numRead	读取缓存的重试次数。作用：当未获取锁的服务器获取缓存时数据为空时，可以重试多次
// oneTime	读取缓存重试间隔时间，单位：毫秒
func (cacheThis *getOrSet) GetOrSet(ctx context.Context, key string, setFunc func() (value any, notExist bool, err error), getFunc func() (value any, notExist bool, err error), numLock, numRead uint8, oneTime time.Duration) (value any, notExist bool, err error) {
	value, notExist, err = getFunc()
	if !notExist || err != nil {
		return
	}
	resultTmp, err, shared := cacheThis.sfg.Do(key, func() (result any, err error) { // 防止当前服务器并发
		numLock, numRead, oneTime, isSetTtl := cacheThis.retryInfo(numLock, numRead, oneTime)
		var isSet bool
		isSetKey := cacheThis.keyOfIsSet(key)
		for range numLock {
			isSet, err = cacheThis.cache().SetNX(ctx, isSetKey, ``, isSetTtl).Result() // 防止不同服务器并发
			if err != nil {
				return
			}
			if isSet {
				defer func() {
					if rec := recover(); rec != nil { //防止panic导致redis锁长时间没释放，造成频繁执行getFunc()方法
						err = errors.New(`设置缓存panic错误：` + gconv.String(rec) + `。栈信息：` + string(debug.Stack()))
						cacheThis.cache().Del(ctx, isSetKey) //报错时，删除redis锁缓存Key，允许其它服务器重新尝试设置缓存
						// g.Log().Error(ctx, err)
					} else if ctxErr := ctx.Err(); ctxErr != nil { //上下文取消或超时，删除redis锁缓存Key，允许其它服务器重新尝试设置缓存
						cacheThis.cache().Del(ctx, isSetKey)
						// g.Log().Error(ctx, fmt.Errorf(`设置缓存上下文错误：%w`, ctxErr))
					}
				}()
				value, notExist, err = setFunc()
				result = &getOrSetResult{value: value, notExist: notExist}
				if notExist || err != nil {
					cacheThis.cache().Del(ctx, isSetKey) //报错时，删除redis锁缓存Key，允许其它服务器重新尝试设置缓存
					return
				}
				cacheThis.goCache.Set(isSetKey, struct{}{}, isSetTtl)
				cacheThis.cache().PExpire(ctx, isSetKey, isSetTtl)
				return
			}
			for range numRead { // 等待读取数据
				value, notExist, err = getFunc()
				if err != nil {
					return
				}
				result = &getOrSetResult{value: value, notExist: notExist}
				if !notExist /* || err != nil */ {
					pttl, _ := cacheThis.cache().PTTL(ctx, isSetKey).Result()
					cacheThis.goCache.Set(isSetKey, struct{}{}, time.Until(time.Now().Add(pttl)))
					return
				}
				// 放for前面执行。坏处：首次读取缓存有延迟；好处：减少缓存压力
				// 放for后面执行。好处：首次读取缓存没有延迟；坏处：增加缓存压力（通过当前服务器 上锁【getOrSetMu】 和 缓存【goCache】 可保证不会对缓存造成压力，除非服务器数量庞大）
				time.Sleep(oneTime)
			}
		}
		/*
		   出现该错误的情况：
		   	1：所有服务器执行方法时都报错了。一般不大可能出现这种情况，概率极低
		   	2：redis服务负载过高，需要及时做优化了。解决方案：扩容或分库
		*/
		err = utils.NewErrorCode(ctx, 99999000, fmt.Sprintf(`尝试多次查询缓存失败:%s`, key))
		return
	})
	if shared {
		if err != nil {
			return
		}
		result := resultTmp.(*getOrSetResult)
		value = result.value
		notExist = result.notExist
	}
	return
}

func (cacheThis *getOrSet) Del(ctx context.Context, key string, delFunc func() bool, oneTime time.Duration) {
	isSetKey := cacheThis.keyOfIsSet(key)
	var pttl time.Duration
	_, expireTime, ok := cacheThis.goCache.GetWithExpiration(isSetKey)
	if ok {
		pttl = time.Until(expireTime)
	} else {
		pttl, _ = cacheThis.cache().PTTL(ctx, isSetKey).Result()
	}
	if pttl <= 0 {
		delFunc()
		return
	}
	// 有并发缓存时（可能正在缓存旧数据），等待缓存成功后再删除缓存
	isDelKey := cacheThis.keyOfIsDel(key)
	isDel, err := cacheThis.cache().SetNX(ctx, isDelKey, ``, pttl).Result()
	if err != nil {
		return
	}
	if isDel {
		if oneTime == 0 {
			oneTime = 200 * time.Millisecond
		}
		var i time.Duration = 0
		for i < pttl {
			time.Sleep(oneTime)
			if delFunc() {
				cacheThis.goCache.Delete(isSetKey)
				cacheThis.cache().Del(ctx, isSetKey, isDelKey)
				return
			}
			i += oneTime
		}
	}
}

/* // 删除时需同时删除redis竞争锁。建议：调用GetOrSet方法的缓存删除时也使用该方法。在缓存-删除-重设缓存三个步骤连续执行时，在第三步重设缓存会因redis竞争锁未删除报错：尝试多次查询缓存失败
func (cacheThis *getOrSet) Del(ctx context.Context, keyArr ...string) {
	isSetKeyArr := make([]string, len(keyArr))
	for index := range keyArr {
		isSetKeyArr[index] = cacheThis.keyOfIsSet(keyArr[index])
		cacheThis.goCache.Delete(isSetKeyArr[index])
	}
	cacheThis.cache().Del(ctx, isSetKeyArr...)
} */

// 错误最大缓存时间
func (cacheThis *getOrSet) MaxTtlOfErr(numLock, numRead uint8, oneTime time.Duration, defTtl time.Duration) time.Duration {
	_, _, _, isSetTtl := cacheThis.retryInfo(numLock, numRead, oneTime)
	if isSetTtl < defTtl {
		return defTtl
	}
	return isSetTtl
}
