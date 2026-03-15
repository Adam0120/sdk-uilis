package requests

import (
	"github.com/Adam0120/sdk-uilis/app"
	"github.com/Adam0120/sdk-uilis/config"
	"github.com/Adam0120/sdk-uilis/requests/validators"
	"github.com/gin-gonic/gin"
	"github.com/thedevsaddam/govalidator"
	"strings"
)

type LoginByPhoneRequest struct {
	Phone      string `json:"phone" valid:"phone"`
	Password   string `json:"password,omitempty" valid:"password" `
	SubType    string `json:"subscribe_type,omitempty" valid:"subscribe_type" `
	VerifyCode string `json:"verify_code" valid:"verify_code"`
}

// LoginByPhone 验证表单，返回长度等于零即通过
func LoginByPhone(data interface{}, c *gin.Context) map[string][]string {

	rules := govalidator.MapData{
		"phone":       []string{"required", "digits:11"},
		"password":    []string{"min:6", "max:16"},
		"verify_code": []string{"required", "digits:6"},
	}
	messages := govalidator.MapData{
		"phone": []string{
			"required:手机号为必填",
			"digits:手机号长度必须为 11 位的数字",
		},
		"password": []string{
			"required:密码为必填项",
			"min:密码长度需大于 6",
			"max:密码长度需小于 16",
		},
		"verify_code": []string{
			"required:验证码答案必填",
			"digits:验证码长度必须为 6 位的数字",
		},
	}

	errs := validate(data, rules, messages)

	// 手机验证码
	_data := data.(*LoginByPhoneRequest)
	if (app.IsWhiteList(c) || !app.IsProduction()) && strings.HasPrefix(_data.Phone, config.GetString("verifycode.debug_phone_prefix")) && _data.VerifyCode == config.GetString("verifycode.debug_code") {
		return errs
	}
	errs = validators.ValidateVerifyCode(_data.Phone, _data.VerifyCode, errs)

	return errs
}

type LoginByPasswordRequest struct {
	LoginID  string `valid:"login_id" json:"login_id"`
	Password string `valid:"password" json:"password,omitempty"`
}

// LoginByPassword 验证表单，返回长度等于零即通过
func LoginByPassword(data interface{}, c *gin.Context) map[string][]string {
	rules := govalidator.MapData{
		"login_id": []string{"required", "digits:11"},
		"password": []string{"required", "min:6", "max:16"},
	}
	messages := govalidator.MapData{
		"login_id": []string{
			"required:登录 ID 为必填项，支持手机号、邮箱和用户名",
			"min:登录 ID 长度需大于 3",
		},
		"password": []string{
			"required:密码为必填项",
			"min:密码长度需大于 6",
			"max:密码长度需小于 16",
		},
	}
	errs := validate(data, rules, messages)
	return errs
}

type LoginByPasswordRequestV2 struct {
	T        string `valid:"t" json:"t"`
	Sign     string `valid:"sign" json:"sign"`
	Phone    string `valid:"phone" json:"phone"`
	Password string `valid:"password" json:"password,omitempty"`
}

// LoginByPassword 验证表单，返回长度等于零即通过
func LoginByPasswordV2(data interface{}, c *gin.Context) map[string][]string {
	rules := govalidator.MapData{
		"phone":    []string{"required", "digits:11"},
		"password": []string{"required", "min:6", "max:16"},
		"sign":     []string{"required"},
		"t":        []string{"required"},
	}
	messages := govalidator.MapData{
		"phone": []string{
			"required:手机为必填项",
			"digits:手机号长度不够",
		},
		"password": []string{
			"required:密码为必填项",
			"min:密码长度需大于 6",
			"max:密码长度需小于 16",
		},
		"t": []string{
			"required:t为必填项",
		},
		"sign": []string{
			"required:sign为必填项",
		},
	}
	errs := validate(data, rules, messages)
	return errs
}

// LoginTokenValid 验证表单，返回长度等于零即通过
func LoginTokenValid(data interface{}, c *gin.Context) map[string][]string {

	rules := govalidator.MapData{
		"uid":         []string{"required"},
		"app_id":      []string{"required", "digits:4"},
		"access_key":  []string{"required"},
		"merchant_id": []string{"required"},
		"version":     []string{"required"},
		"timestamp":   []string{"required", "digits:13"},
		"sign":        []string{"required", "alpha_num"},
	}
	messages := govalidator.MapData{
		"uid": []string{
			"required:uid 为必填项",
		},
		"merchant_id": []string{
			"required:merchant_id 为必填项",
		},
		"app_id": []string{
			"required:app_id 为必填项",
			"digits:app_id 限定为 4 位数字",
		},
		"version": []string{
			"required:version 为必填项",
		},
		"sign": []string{
			"required:sign 必填",
			"alpha_num:sign 格式错误，只允许数字和英文",
		},
		"timestamp": []string{
			"required:timestamp 必填",
			"digits:timestamp 为当前微妙数",
		},
		"access_key": []string{
			"required:access_key 必填",
			"alpha_num:access_key 格式错误，只允许数字和英文",
		},
	}

	errs := validate(data, rules, messages)

	return errs
}

// LoginOutValid 验证表单，返回长度等于零即通过
func LoginOutValid(data interface{}, c *gin.Context) map[string][]string {

	rules := govalidator.MapData{
		"uid":       []string{"required"},
		"app_id":    []string{"required", "digits:4"},
		"timestamp": []string{"required", "digits:10"},
	}
	messages := govalidator.MapData{
		"uid": []string{
			"required:uid 为必填项",
		},
		"app_id": []string{
			"required:app_id 为必填项",
			"digits:app_id 限定为 4 位数字",
		},
		"timestamp": []string{
			"required:timestamp 必填",
			"digits:timestamp 为当前微妙数",
		},
	}

	errs := validate(data, rules, messages)

	return errs
}
