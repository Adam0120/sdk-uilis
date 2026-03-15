// Package limiter 处理限流逻辑
package limiter

import (
	"github.com/Adam0120/sdk-utils/config"
	"github.com/Adam0120/sdk-utils/wtredis"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	limiterlib "github.com/ulule/limiter/v3"
	sredis "github.com/ulule/limiter/v3/drivers/store/redis"
)

// GetKeyIP 获取 Limitor 的 Key，IP
func GetKeyIP(c *gin.Context) string {
	return c.ClientIP()
}

// GetKeyRouteWithIP Limitor 的 Key，路由+IP，针对单个路由做限流
func GetKeyRouteWithIP(c *gin.Context) string {
	return routeToKeyString(c.FullPath()) + c.ClientIP()
}

var limiterObj *limiterlib.Limiter

func InitLimiter() {
	// 初始化存储，使用我们程序里共用的 redis.Redis 对象
	store, err := sredis.NewStoreWithOptions(wtredis.Redis.Client, limiterlib.StoreOptions{
		Prefix: config.GetString("app.name") + ":limiter",
	})
	if err != nil {
		panic("InitLimiterERROR:" + err.Error())
	}

	// 使用上面的初始化的 limiter.Rate 对象和存储对象
	limiterObj = limiterlib.New(store, limiterlib.Rate{
		Formatted: "10-S",
		Period:    1 * time.Second,
		Limit:     10,
	})
}

// CheckRate 检测请求是否超额
func CheckRate(c *gin.Context, key string) (limiterlib.Context, error) {
	if c.GetBool("limiter-once") {
		return limiterObj.Peek(c, key)
	} else {
		c.Set("limiter-once", true)
		return limiterObj.Get(c, key)
	}
}

// routeToKeyString 辅助方法，将 URL 中的 / 格式为 -
func routeToKeyString(routeName string) string {
	routeName = strings.ReplaceAll(routeName, "/", "-")
	routeName = strings.ReplaceAll(routeName, ":", "_")
	return routeName
}
