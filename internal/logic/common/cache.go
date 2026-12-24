package common

import (
	"context"
	"errors"
	"strconv"
	"strings"

	_ "github.com/gogf/gf/contrib/nosql/redis/v2"
	"github.com/gogf/gf/v2/database/gredis"
	"github.com/gogf/gf/v2/os/gcache"
	"github.com/wingfeng/idxadmin/internal/conf"
	"github.com/wingfeng/idxadmin/internal/dao"
	"github.com/wingfeng/idxadmin/internal/model/entity"
)

var Cache *gcache.Cache

// cachePrefix 与 idx 服务端 repocache 的键前缀保持一致，格式为 oauth2:<tenant>:。
var cachePrefix = "oauth2:idx:"

// RemoveUserCache 清除用户的 ID、名称与密码哈希缓存，用户资料或密码变更后调用。
// userID 或 userName 为空时跳过对应的键。
func RemoveUserCache(ctx context.Context, userID, userName string) error {
	keys := make([]string, 0, 3)
	if userID != "" {
		keys = append(keys, cachePrefix+"user:id:"+userID)
	}
	if userName != "" {
		name := strings.ToLower(userName)
		keys = append(keys, cachePrefix+"user:name:"+name, cachePrefix+"user:pwd:"+name)
	}
	return removeCacheKeys(ctx, keys...)
}

// RemoveUserCacheByIDs 按用户 ID 批量清理用户缓存。
// 用于角色、组成员变更这类不直接操作用户表、但会影响缓存中用户数据的场景。
func RemoveUserCacheByIDs(ctx context.Context, userIDs []int64) error {
	if len(userIDs) == 0 {
		return nil
	}
	users := make([]entity.Users, 0, len(userIDs))
	err := dao.Users.Ctx(ctx).
		Fields(dao.Users.Columns().Id, dao.Users.Columns().UserName).
		WhereIn(dao.Users.Columns().Id, userIDs).
		Scan(&users)
	if err != nil {
		return err
	}
	errs := make([]error, 0, len(users))
	for _, user := range users {
		if err = RemoveUserCache(ctx, strconv.FormatInt(int64(user.Id), 10), user.UserName); err != nil {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}

// RemoveClientCache 清除客户端缓存，clientId 为 clients.client_id，idx 服务端的缓存键不区分大小写。
func RemoveClientCache(ctx context.Context, clientIds ...string) error {
	keys := make([]string, 0, len(clientIds))
	for _, clientId := range clientIds {
		if clientId == "" {
			continue
		}
		keys = append(keys, cachePrefix+"client:"+strings.ToLower(clientId))
	}
	return removeCacheKeys(ctx, keys...)
}

func removeCacheKeys(ctx context.Context, keys ...string) error {
	errs := make([]error, 0, len(keys))
	for _, key := range keys {
		if _, err := Cache.Remove(ctx, key); err != nil {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}

func init() {
	ctx := context.Background()
	options := conf.GetOptions(ctx)
	cachePrefix = "oauth2:" + options.Tenant + ":"
	var (
		err error

		redisConfig = &gredis.Config{
			Address: options.RedisUrl,
			Db:      options.RedisDB,
		}
	)

	Cache = gcache.New()
	// Create redis client object.
	redis, err := gredis.New(redisConfig)
	if err != nil {
		panic(err)
	}
	// Create redis cache adapter and set it to cache object.
	Cache.SetAdapter(gcache.NewAdapterRedis(redis))
}
