// Package wtredis 工具包
package wtredis

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/Adam0120/sdk-uilis/config"
	"github.com/Adam0120/sdk-uilis/logger"
	"github.com/go-redis/redis/v8"
	"strconv"
	"sync"
	"time"
)

// RedisClient Redis 服务
type RedisClient struct {
	Client  *redis.Client
	Context context.Context
}

// once 确保全局的 Redis 对象只实例一次
var once sync.Once

// Redis 全局 Redis，使用 db 1
var Redis *RedisClient

// ConnectRedis 连接 redis 数据库，设置全局的 Redis 对象
func ConnectRedis() {
	once.Do(func() {
		Redis = NewClient()
	})
}

// NewClient 创建一个新的 redis 连接
func NewClient() *RedisClient {

	// 初始化自定的 RedisClient 实例
	rds := &RedisClient{}
	// 使用默认的 context
	rds.Context = context.Background()

	// 使用 redis 库里的 NewClient 初始化连接
	rds.Client = redis.NewClient(&redis.Options{
		Addr:     fmt.Sprintf("%v:%v", config.GetString("redis.host"), config.GetString("redis.port")),
		Username: config.GetString("redis.username"),
		Password: config.GetString("redis.password"),
		DB:       config.GetInt("redis.database"),
	})

	// 测试一下连接
	err := rds.Ping()
	logger.LogIf(err)

	return rds
}

// Ping 用以测试 redis 连接是否正常
func (rds RedisClient) Ping() error {
	_, err := rds.Client.Ping(rds.Context).Result()
	return err
}

// SetExpiration 设置 key 对应的 过期时间，且设置 expiration 过期时间
func (rds RedisClient) SetExpiration(key string, expiration time.Duration) bool {
	if err := rds.Client.Expire(rds.Context, key, expiration).Err(); err != nil {
		logger.ErrorString("Redis", "Set", err.Error())
		return false
	}
	return true
}

// Set 存储 key 对应的 value，且设置 expiration 过期时间
func (rds RedisClient) Set(key string, value interface{}, expiration time.Duration) bool {
	if err := rds.Client.Set(rds.Context, key, value, expiration).Err(); err != nil {
		logger.ErrorString("Redis", "Set", err.Error())
		return false
	}
	return true
}

func (rds RedisClient) SetObj(key string, obj interface{}, expireTime time.Duration) {
	b, err := json.Marshal(&obj)
	logger.LogIf(err)
	rds.Set(key, string(b), expireTime)
}

func (rds RedisClient) MSet(keyValue map[string]interface{}) bool {
	if err := rds.Client.MSet(rds.Context, keyValue).Err(); err != nil {
		logger.ErrorString("Redis", "MSet", err.Error())
		return false
	}
	return true
}

func (rds RedisClient) MSetObj(keyValue map[string]interface{}) bool {
	for s, v := range keyValue {
		b, err := json.Marshal(&v)
		if err != nil {
			logger.ErrorString("Redis", "MSetObj", err.Error())
			return false
		}
		keyValue[s] = string(b)
	}
	return rds.MSet(keyValue)
}

// Get 获取 key 对应的 value
func (rds RedisClient) Get(key string) string {
	result, err := rds.Client.Get(rds.Context, key).Result()
	if err != nil {
		if err != redis.Nil {
			logger.ErrorString("Redis", "Get", err.Error())
		}
		return ""
	}
	return result
}

// MGet 获取 key 对应的 value
func (rds RedisClient) MGet(keys ...string) (result []interface{}) {
	result, err := rds.Client.MGet(rds.Context, keys...).Result()
	if err != nil {
		if err != redis.Nil {
			logger.ErrorString("Redis", "MGet", err.Error())
		}
		return
	}
	return
}

func (rds RedisClient) Exist(key ...string) bool {
	res, err := rds.Client.Exists(rds.Context, key...).Result()
	if err != nil {
		if err != redis.Nil {
			logger.ErrorString("Redis", "MGet", err.Error())
		}
		return false
	}
	return res >= 1
}

func (rds RedisClient) GetToObject(key string, wanted interface{}) {
	val := rds.Get(key)
	if len(val) > 0 {
		err := json.Unmarshal([]byte(val), &wanted)
		logger.LogIf(err)
	}
}

// Has 判断一个 key 是否存在，内部错误和 redis.Nil 都返回 false
func (rds RedisClient) Has(key string) bool {
	_, err := rds.Client.Get(rds.Context, key).Result()
	if err != nil {
		if err != redis.Nil {
			logger.ErrorString("Redis", "Has", err.Error())
		}
		return false
	}
	return true
}

// Del 删除存储在 redis 里的数据，支持多个 key 传参
func (rds RedisClient) Del(keys ...string) bool {
	if err := rds.Client.Del(rds.Context, keys...).Err(); err != nil {
		logger.ErrorString("Redis", "Del", err.Error())
		return false
	}
	return true
}

// FlushDB 清空当前 redis db 里的所有数据
func (rds RedisClient) FlushDB() bool {
	if err := rds.Client.FlushDB(rds.Context).Err(); err != nil {
		logger.ErrorString("Redis", "FlushDB", err.Error())
		return false
	}
	return true
}
func (rds RedisClient) GetInBy(key string) string {
	result, err := rds.Client.Incr(rds.Context, key).Result()
	if err != nil && err != redis.Nil {
		logger.ErrorString("Redis", "GetInBy", err.Error())
		return ""
	}
	return strconv.FormatInt(result, 10)
}

// Increment 当参数只有 1 个时，为 key，其值增加 1。
// 当参数有 2 个时，第一个参数为 key ，第二个参数为要增加的值 int64 类型。
func (rds RedisClient) Increment(parameters ...interface{}) bool {
	switch len(parameters) {
	case 1:
		key := parameters[0].(string)
		if err := rds.Client.Incr(rds.Context, key).Err(); err != nil {
			logger.ErrorString("Redis", "Increment", err.Error())
			return false
		}
	case 2:
		key := parameters[0].(string)
		value := parameters[1].(int64)
		if err := rds.Client.IncrBy(rds.Context, key, value).Err(); err != nil {
			logger.ErrorString("Redis", "Increment", err.Error())
			return false
		}
	default:
		logger.ErrorString("Redis", "Increment", "参数过多")
		return false
	}
	return true
}

// Decrement 当参数只有 1 个时，为 key，其值减去 1。
// 当参数有 2 个时，第一个参数为 key ，第二个参数为要减去的值 int64 类型。
func (rds RedisClient) Decrement(parameters ...interface{}) bool {
	switch len(parameters) {
	case 1:
		key := parameters[0].(string)
		if err := rds.Client.Decr(rds.Context, key).Err(); err != nil {
			logger.ErrorString("Redis", "Decrement", err.Error())
			return false
		}
	case 2:
		key := parameters[0].(string)
		value := parameters[1].(int64)
		if err := rds.Client.DecrBy(rds.Context, key, value).Err(); err != nil {
			logger.ErrorString("Redis", "Decrement", err.Error())
			return false
		}
	default:
		logger.ErrorString("Redis", "Decrement", "参数过多")
		return false
	}
	return true
}

func (rds RedisClient) LockLucky(key string) bool {
	rs, _ := rds.Client.Do(rds.Context, "SET", "lock_lucky:"+key, 1, "EX", 3, "NX").Result()
	if rs == "OK" {
		return true
	}
	return false
}

func (rds RedisClient) UnLockLucky(key string) bool {
	rs, _ := rds.Client.Do(rds.Context, "DEL", "lock_lucky:"+key).Result()
	if rs == "OK" {
		return true
	}
	return false
}

func IsRedisNilErr(err error) bool {
	return err != nil && err != redis.Nil
}
