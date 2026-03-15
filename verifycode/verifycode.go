// Package verifycode 用以发送手机验证码和邮箱验证码
package verifycode

import (
	"errors"
	"fmt"
	"github.com/Adam0120/sdk-utils/aliyun"
	"github.com/Adam0120/sdk-utils/app"
	"github.com/Adam0120/sdk-utils/config"
	"github.com/Adam0120/sdk-utils/helpers"
	"github.com/Adam0120/sdk-utils/logger"
	"github.com/Adam0120/sdk-utils/mail"
	"github.com/Adam0120/sdk-utils/wtredis"
	"strings"
	"sync"
)

type VerifyCode struct {
	Store Store
}

var once sync.Once
var internalVerifyCode *VerifyCode

// NewVerifyCode 单例模式获取
func NewVerifyCode() *VerifyCode {
	once.Do(func() {
		internalVerifyCode = &VerifyCode{
			Store: &RedisStore{
				RedisClient: wtredis.Redis,
				// 增加前缀保持数据库整洁，出问题调试时也方便
				KeyPrefix: config.GetString("app.name") + ":verifycode:",
			},
		}
	})

	return internalVerifyCode
}

func (vc *VerifyCode) SendSMS(phone string) error {
	// 生成验证码
	code := vc.generateVerifyCode(phone)
	// 方便本地和 API 自动测试
	if !app.IsProduction() && strings.HasPrefix(phone, config.GetString("verifycode.debug_phone_prefix")) {
		return nil
	}
	if !helpers.CheckMobile(phone) {
		return errors.New("非法手机号")
	}
	// 发送短信
	err := aliyun.SendSMS(phone, code)
	if err == nil {
		// 将验证码及 KEY（邮箱或手机号）存放到 Redis 中并设置过期时间
		vc.Store.Set(phone, code)
	}
	return err
}

func (vc *VerifyCode) generateVerifyCode(key string) string {
	code := helpers.RandInt(config.GetInt("verifycode.code_length"))
	logger.DebugJSON("验证码", "生成验证码", map[string]string{key: code})
	return code
}

// CheckAnswer 检查用户提交的验证码是否正确，key 可以是手机号或者 Email
func (vc *VerifyCode) CheckAnswer(key string, answer string) bool {
	logger.DebugJSON("验证码", "检查验证码", map[string]string{key: answer})
	return vc.Store.Verify(key, answer)
}

// SendWarningEmail 发送警告邮件验证码
func SendWarningEmail(info string) error {
	// 获取管理员邮箱
	email := config.Get("app.admin_email")
	content := fmt.Sprintf("<h4>%s</h4>", info)
	// 发送邮件
	mail.NewMailer().Send(mail.Email{
		From: mail.From{
			Address: config.GetString("mail.from.address"),
			Name:    config.GetString("mail.from.name"),
		},
		To:      []string{email},
		Subject: "告警邮件",
		HTML:    []byte(content),
	})

	return nil
}
