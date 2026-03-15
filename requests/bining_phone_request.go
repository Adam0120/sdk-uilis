package requests

import (
	"github.com/Adam0120/sdk-utils/app"
	"github.com/Adam0120/sdk-utils/config"
	"github.com/Adam0120/sdk-utils/requests/validators"
	"github.com/gin-gonic/gin"
	"github.com/thedevsaddam/govalidator"
	"strings"
)

type BindingPhoneRequest struct {
	Uid    int64  `valid:"uid" json:"uid" form:"uid"`
	RoleId int64  `valid:"role_id" json:"role_id" form:"role_id"`
	Phone  string `valid:"phone" json:"phone" form:"phone"`
	Code   string `valid:"code" json:"code" form:"code"`
	T      string `valid:"t" json:"t" form:"phone"`
	Sign   string `valid:"sign" json:"sign" form:"phone"`
}

func BindingPhoneVerify(data interface{}, c *gin.Context) map[string][]string {
	rules := govalidator.MapData{
		"uid":     []string{"required"},
		"role_id": []string{"required"},
		"phone":   []string{"required", "digits:11"},
		"code":    []string{"required"},
		"t":       []string{"required"},
		"sign":    []string{"required"},
	}
	messages := govalidator.MapData{
		"uid": []string{
			"required:当前账户错误",
		},
		"role_id": []string{
			"required:当前角色错误",
		},
		"phone": []string{
			"required:当前手机不正确",
			"digits:当前手机不正确",
		},
		"code": []string{
			"required:验证码不正确",
		},
		"t": []string{
			"required:参数不正确",
		},
		"sign": []string{
			"required:签名不正确",
		},
	}

	errs := validate(data, rules, messages)
	_data := data.(*BindingPhoneRequest)
	if (app.IsWhiteList(c) || !app.IsProduction()) && strings.HasPrefix(_data.Phone, config.GetString("verifycode.debug_phone_prefix")) && _data.Code == config.GetString("verifycode.debug_code") {
		return errs
	}
	errs = validators.ValidateVerifyCode(_data.Phone, _data.Code, errs)
	return errs
}

func IsBindPhoneVerify(data interface{}, c *gin.Context) map[string][]string {
	rules := govalidator.MapData{
		"role_id": []string{"required"},
		"t":       []string{"required"},
		"sign":    []string{"required"},
	}
	messages := govalidator.MapData{
		"role_id": []string{
			"required:当前角色错误",
		},
		"t": []string{
			"required:参数不正确",
		},
		"sign": []string{
			"required:签名不正确",
		},
	}

	errs := validate(data, rules, messages)

	return errs
}
