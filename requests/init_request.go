package requests

import (
	"github.com/gin-gonic/gin"
	"github.com/thedevsaddam/govalidator"
)

type SdkInitRequest struct {
	AppId  string `json:"app_id" valid:"app_id"`
	AppKey string `json:"app_key" valid:"app_key"`
}

// SdkInit 验证表单，返回长度等于零即通过
func SdkInit(data interface{}, c *gin.Context) map[string][]string {

	rules := govalidator.MapData{
		"app_id":  []string{"required"},
		"app_key": []string{"required"},
	}
	messages := govalidator.MapData{
		"app_id": []string{
			"required:app_id 为必填项",
		},
		"app_key": []string{
			"required:app_key 为必填项",
		},
	}

	errs := validate(data, rules, messages)
	return errs
}
