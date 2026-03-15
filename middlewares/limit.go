package middlewares

import (
	"github.com/Adam0120/sdk-uilis/app"
	"github.com/Adam0120/sdk-uilis/config"
	"github.com/Adam0120/sdk-uilis/limiter"
	"github.com/Adam0120/sdk-uilis/logger"
	"github.com/Adam0120/sdk-uilis/response"
	"github.com/gin-gonic/gin"
)

func LimitIP() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 针对 IP 限流
		key := limiter.GetKeyIP(c)
		if ok := limitHandler(c, key); !ok {
			return
		}
		c.Next()
	}
}

// LimitPerRoute 限流中间件，用在单独的路由中
func LimitPerRoute() gin.HandlerFunc {
	return func(c *gin.Context) {

		// 针对单个路由，增加访问次数
		c.Set("limiter-once", false)

		// 针对 IP + 路由进行限流
		key := limiter.GetKeyRouteWithIP(c)
		if ok := limitHandler(c, key); !ok {
			return
		}
		c.Next()
	}
}

func limitHandler(c *gin.Context, key string) bool {
	if !config.GetBool("app.api_limit", true) || app.IsWhiteList(c) {
		return true
	}
	// 获取超额的情况
	rate, err := limiter.CheckRate(c, key)
	if err != nil {
		logger.LogIf(err)
		response.Fill(c, response.ServerErr)
		return false
	}

	if rate.Reached {
		// 提示用户超额了
		response.Fill(c, response.ApiLimitErr)
		return false
	}

	return true
}
