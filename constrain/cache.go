package constrain

import (
	"time"
)

type CacheItem struct {
	Object     any
	Expiration int64
}

// Returns true if the item has expired.
func (item CacheItem) Expired() bool {
	if item.Expiration == 0 {
		return false
	}
	return time.Now().UnixNano() > item.Expiration
}

// ICache 抽象了 patrickmn/go-cache 的核心操作方法
type ICache interface {
	// 基础读写与过期设置
	Set(k string, x any, d time.Duration)
	SetDefault(k string, x any)
	Add(k string, x any, d time.Duration) error
	Replace(k string, x any, d time.Duration) error

	Get(k string) (any, bool)
	GetWithExpiration(k string) (any, time.Time, bool)

	// 删除与清理
	Delete(k string)
	DeleteExpired()
	Flush()

	// 原子计数与状态查询
	Increment(k string, n int64) error
	Decrement(k string, n int64) error
	Items() map[string]CacheItem
	ItemCount() int

	// 驱逐回调
	OnEvicted(f func(string, any))
}
