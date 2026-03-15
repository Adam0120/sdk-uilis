// Package middlewares Gin 中间件
package middlewares

import (
	"github.com/Adam0120/sdk-uilis/jwt"
	"github.com/Adam0120/sdk-uilis/models/user"
	"github.com/Adam0120/sdk-uilis/response"
	"github.com/gin-gonic/gin"
)

func AuthJWT() gin.HandlerFunc {
	return func(c *gin.Context) {

		// 从标头 Authorization:Bearer xxxxx 中获取信息，并验证 JWT 的准确性
		claims, err := jwt.NewJWT().ParserToken(c)

		// JWT 解析失败，有错误发生
		if err != nil {
			response.SuccessData(c, gin.H{
				"code":    response.InvalidToken,
				"message": err.Error(),
			})
			return
		}
		//if c.GetHeader("X-Udid") != claims.Udid {
		//	response.SuccessData(c, gin.H{
		//		"code":    response.InvalidToken,
		//		"message": "非法登录设备",
		//	})
		//	return
		//}
		//device := cache.Get("login_device:" + claims.UserUID)
		//if device == "" {
		//	cache.SetString("login_device:"+claims.UserUID, c.GetHeader("X-Udid"), 24*time.Hour)
		//} else {
		//	if device != c.GetHeader("X-Udid") {
		//		response.SuccessData(c, gin.H{
		//			"code":    response.InvalidToken,
		//			"message": "",
		//		})
		//		return
		//	}
		//}

		// JWT 解析成功，设置用户信息
		userModel := user.GetByUid(claims.UserUID)
		if userModel.ID == 0 {
			response.SuccessData(c, gin.H{
				"code":    response.InvalidToken,
				"message": "用户不存在",
			})
			return
		}
		if len(userModel.Password) >= 8 && userModel.Password[:8] != claims.Code {
			response.SuccessData(c, gin.H{
				"code":    response.InvalidToken,
				"message": "密码已修改，请重新登录",
			})
			return
		}
		// 将用户信息存入 gin.context 里，后续 auth 包将从这里拿到当前用户数据
		c.Set("current_user", userModel)
		c.Set("current_user_id", claims.UserID)
		c.Set("current_user_uid", claims.UserUID)
		c.Next()
	}
}
