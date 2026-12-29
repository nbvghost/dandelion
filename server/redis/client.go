package redis

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"reflect"
	"sync"
	"time"

	"github.com/go-redis/redis/v8"
	"github.com/nbvghost/dandelion/config"
	"github.com/nbvghost/dandelion/constrain"
)

type client struct {
	sync.RWMutex
	once    sync.Once
	client  *redis.Client
	options *config.RedisOptions
}

func (m *client) TryLock(parentCtx context.Context, key string, wait ...time.Duration) (bool, func()) {

	waitTime := time.Duration(0)
	if len(wait) > 0 {
		waitTime = wait[0] + time.Minute
	}

	//log.Println(context.WithoutCancel(parentCtx).Err())

	_ctx, ctxCancel := context.WithCancel(context.WithoutCancel(context.Background()))
	cancel := func() {
		if err := m.GetClient().Del(context.Background(), key).Err(); err != nil {
			log.Println(err)
		}
		ctxCancel()
	}
	start := time.Now()

	for time.Now().Sub(start) <= waitTime || waitTime == 0 {
		ok := m.GetClient().SetNX(_ctx, key, "lock", time.Minute)
		log.Println(fmt.Sprintf("redis lock:%v,%v,%v", ok.Val(), ok.Err(), ok))
		if ok.Val() {
			//获取锁成功
			go func() {
				t := time.NewTicker(time.Second * 10)
				defer t.Stop()
				for {
					select {
					case <-_ctx.Done():
						return
					case <-t.C:
						expireOK := m.GetClient().Expire(_ctx, key, time.Minute)
						if !expireOK.Val() {
							log.Println("lock设置key过期时间失败")
						}
					}
				}
			}()
			return true, cancel
		} else {
			//获取锁失败
			if waitTime == 0 {
				break
			}
			time.Sleep(time.Second)
		}
	}
	return false, nil
}
func (m *client) Keys(ctx context.Context, key string) []string {
	return m.GetClient().Keys(ctx, key).Val()
}
func (m *client) Del(ctx context.Context, keys ...string) (int64, error) {

	return m.GetClient().Del(ctx, keys...).Result()
}
func (m *client) Get(ctx context.Context, key string) (string, error) {
	return m.GetClient().Get(ctx, key).Result()
}
func (m *client) GenerateUID(ctx context.Context, maxID int64) (uint64, error) {
	key := NewUIDKey()
	mUID := m.GetClient().Get(ctx, key)
	v, _ := mUID.Uint64()
	if v == 0 {
		if maxID < 1000000 {
			maxID = 1000001
		}
		var err error
		_, err = m.GetClient().IncrBy(ctx, key, maxID).Uint64()
		if err != nil {
			return 0, err
		}
	}
	v, err := m.GetClient().Incr(ctx, key).Uint64()
	if err != nil {
		return 0, err
	}
	return v, nil
}
func (m *client) GetEx(ctx context.Context, key string, expiration time.Duration) (string, error) {
	return m.GetClient().GetEx(ctx, key, expiration).Result()
}
func (m *client) Incr(ctx context.Context, key string) (int64, error) {
	return m.GetClient().Incr(ctx, key).Result()
}
func (m *client) Set(ctx context.Context, key string, value interface{}, expiration time.Duration) error {
	v := reflect.ValueOf(value)
	if v.Kind() == reflect.Ptr {
		v = v.Elem()
		if v.Kind() == reflect.Struct || v.Kind() == reflect.Map || v.Kind() == reflect.Slice {
			marshal, err := json.Marshal(value)
			if err != nil {
				return err
			}
			return m.GetClient().Set(ctx, key, string(marshal), expiration).Err()
		}
	}
	return m.GetClient().Set(ctx, key, value, expiration).Err()
}
func (m *client) Expire(ctx context.Context, key string, expiration time.Duration) error {
	return m.GetClient().Expire(ctx, key, expiration).Err()
}
func (m *client) HSet(ctx context.Context, key string, value map[string]any) error {
	return m.GetClient().HSet(ctx, key, value).Err()
}
func (m *client) HMGet(ctx context.Context, key string, fields ...string) ([]any, error) {
	return m.GetClient().HMGet(ctx, key, fields...).Result()
}
func (m *client) Exists(ctx context.Context, keys ...string) (int64, error) {
	return m.GetClient().Exists(ctx, keys...).Result()
}
func (m *client) HGet(ctx context.Context, key, field string) (string, error) {
	return m.GetClient().HGet(ctx, key, field).Result()
}

/*func (m *client) ListPush(ctx context.Context, key string, values ...any) (int64, error) {
	return m.getClient().LPush(ctx, key, values...).Result()
}
func (m *client) ListLen(ctx context.Context, key string) (int64, error) {
	return m.getClient().LLen(ctx, key).Result()
}
func (m *client) ListIndex(ctx context.Context, key string, index int64) (string, error) {
	return m.getClient().LIndex(ctx, key, index).Result()
}
func (m *client) ListLRem(ctx context.Context, key string, value any) (int64, error) {
	return m.getClient().LRem(ctx, key,0, value).Result()
}*/

func (m *client) SetAdd(ctx context.Context, key string, members ...any) (int64, error) {
	return m.GetClient().SAdd(ctx, key, members...).Result()
}
func (m *client) SetCard(ctx context.Context, key string) (int64, error) {
	return m.GetClient().SCard(ctx, key).Result()
}
func (m *client) SetRem(ctx context.Context, key string, members ...any) (int64, error) {
	return m.GetClient().SRem(ctx, key, members...).Result()
}
func (m *client) SetIsMember(ctx context.Context, key string, member any) (bool, error) {
	return m.GetClient().SIsMember(ctx, key, member).Result()
}

func (m *client) GetClient() redis.Cmdable {
	return m.client
}
func NewClient(options *config.RedisOptions) constrain.IRedis {
	cl := &client{options: options}
	cl.once.Do(func() {
		op := cl.options.ToOptions()
		c := redis.NewClient(&op)
		if r := c.Ping(context.TODO()); r.Err() != nil {
			log.Fatalln(r.Err())
		}
		cl.client = c
	})
	return cl
}
