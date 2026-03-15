package requests

import (
	"github.com/Adam0120/sdk-uilis/app"
	"github.com/Adam0120/sdk-uilis/config"
	"github.com/Adam0120/sdk-uilis/requests/validators"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/thedevsaddam/govalidator"
)

type UserLogOffRequest struct {
	Name     string `valid:"name" json:"name"`
	IdNumber string `valid:"id_number" json:"id_number"`
	Desc     string `valid:"desc" json:"desc,omitempty"`
}

func UserLogOffVerify(data interface{}, c *gin.Context) map[string][]string {
	rules := govalidator.MapData{
		"name":      []string{"required"},
		"id_number": []string{"required"},
	}
	messages := govalidator.MapData{
		"name": []string{
			"required:真实姓名 为必填项",
		},
		"id_number": []string{
			"required:身份证号 为必填项",
		},
	}

	errs := validate(data, rules, messages)
	return errs
}

type UserUpdatePhoneRequest struct {
	Phone      string `json:"phone,omitempty" valid:"phone"`
	VerifyCode string `json:"verify_code,omitempty" valid:"verify_code"`
}

func UserUpdatePhone(data interface{}, c *gin.Context) map[string][]string {
	rules := govalidator.MapData{
		"phone": []string{
			"required",
			"digits:11",
		},
		"verify_code": []string{"required", "digits:6"},
	}
	messages := govalidator.MapData{
		"phone": []string{
			"required:手机号为必填项，参数名称 phone",
			"digits:手机号长度必须为 11 位的数字",
		},
		"verify_code": []string{
			"required:验证码答案必填",
			"digits:验证码长度必须为 6 位的数字",
		},
	}

	errs := validate(data, rules, messages)
	_data := data.(*UserUpdatePhoneRequest)
	if (app.IsWhiteList(c) || !app.IsProduction()) && strings.HasPrefix(_data.Phone, config.GetString("verifycode.debug_phone_prefix")) && _data.VerifyCode == config.GetString("verifycode.debug_code") {
		return errs
	}
	errs = validators.ValidateVerifyCode(_data.Phone, _data.VerifyCode, errs)

	return errs
}

type UserUpdatePasswordRequest struct {
	Password           string `valid:"password" json:"password,omitempty"`
	NewPassword        string `valid:"new_password" json:"new_password,omitempty"`
	NewPasswordConfirm string `valid:"new_password_confirm" json:"new_password_confirm,omitempty"`
}

func UserUpdatePassword(data interface{}, c *gin.Context) map[string][]string {
	rules := govalidator.MapData{
		"password":             []string{"required", "min:6"},
		"new_password":         []string{"required", "min:6"},
		"new_password_confirm": []string{"required", "min:6"},
	}
	messages := govalidator.MapData{
		"password": []string{
			"required:密码为必填项",
			"min:密码长度需大于 6",
		},
		"new_password": []string{
			"required:密码为必填项",
			"min:密码长度需大于 6",
		},
		"new_password_confirm": []string{
			"required:确认密码框为必填项",
			"min:确认密码长度需大于 6",
		},
	}

	// 确保 comfirm 密码正确
	errs := validate(data, rules, messages)
	_data := data.(*UserUpdatePasswordRequest)
	errs = validators.ValidatePasswordConfirm(_data.NewPassword, _data.NewPasswordConfirm, errs)

	return errs
}

type UserRealNameRequest struct {
	Name     string `json:"name,omitempty" valid:"name"`
	IdNumber string `json:"id_number,omitempty" valid:"id_number"`
}

func UserRealName(data interface{}, c *gin.Context) map[string][]string {
	rules := govalidator.MapData{
		"id_number": []string{"required"},
		"name":      []string{"required"},
	}
	messages := govalidator.MapData{
		"name": []string{
			"required:真实姓名为必填项",
		},
		"id_number": []string{
			"required:身份证号码必填",
		},
	}

	errs := validate(data, rules, messages)

	return errs
}
