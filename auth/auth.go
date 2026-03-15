// Package auth 授权相关逻辑
package auth

import (
	"errors"
	"github.com/Adam0120/sdk-utils/helpers"
	"github.com/Adam0120/sdk-utils/logger"
	"github.com/Adam0120/sdk-utils/models/user"
	"github.com/gin-gonic/gin"
)

// Attempt 尝试登录
func Attempt(phone string, password string) (user.User, error) {
	userModel := user.GetByPhone(phone)
	if userModel.ID == 0 {
		return user.User{}, errors.New("账号不存在")
	}

	if !userModel.ComparePasswordMd5(password) {
		return user.User{}, errors.New("密码错误")
	}

	return userModel, nil
}

// LoginByPhone 登录指定用户
func LoginByPhone(phone string) user.User {
	return user.GetByPhone(phone)
}

// LoginByPlatUid 第三方登录指定用户
func LoginByPlatUid(platUid, channel string) user.User {
	return user.GetByPlatId(platUid, channel)
}

// CurrentUser 从 gin.context 中获取当前登录用户
func CurrentUser(c *gin.Context) user.User {
	userModel, ok := c.MustGet("current_user").(user.User)
	if !ok {
		logger.LogIf(errors.New("无法获取用户"))
		return user.User{}
	}
	// db is now a *DB value
	return userModel
}

// CurrentID 从 gin.context 中获取当前登录用户 UID
func CurrentID(c *gin.Context) string {
	return c.GetString("current_user_id")
}

// CurrentUID 从 gin.context 中获取当前登录用户 UID
func CurrentUID(c *gin.Context) string {
	return c.GetString("current_user_uid")
}

func CurrentUIDToUint32(c *gin.Context) uint32 {
	return uint32(helpers.StringToInt(c.GetString("current_user_uid")))
}
