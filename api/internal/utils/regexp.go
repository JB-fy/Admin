package utils

import (
	"regexp"
	"sync"

	"golang.org/x/sync/singleflight"
)

var (
	regexpMap sync.Map
	regexpSfg singleflight.Group
)

func NewRegexp(key string) (obj *regexp.Regexp) {
	objTmp, ok := regexpMap.Load(key)
	if !ok {
		objTmp, _, _ = regexpSfg.Do(key, func() (obj any, err error) {
			obj = regexp.MustCompile(key)
			regexpMap.Store(key, obj)
			return
		})
	}
	obj = objTmp.(*regexp.Regexp)
	return
}
