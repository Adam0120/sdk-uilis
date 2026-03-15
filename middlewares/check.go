// Package middlewares Gin 中间件
package middlewares

import (
	"github.com/Adam0120/sdk-utils/response"
	"github.com/gin-gonic/gin"
)

func ForceHeaders() gin.HandlerFunc {
	return func(c *gin.Context) {
		if len(c.GetHeader("X-Channel")) == 0 ||
			len(c.GetHeader("X-Udid")) == 0 ||
			len(c.GetHeader("X-App-Id")) == 0 ||
			len(c.GetHeader("X-Uid")) == 0 {
			response.Fill(c, response.ParamsErr)
			return
		}
		c.Next()
	}
}
