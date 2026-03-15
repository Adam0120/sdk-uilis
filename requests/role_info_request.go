package requests

import (
	"github.com/gin-gonic/gin"
	"github.com/thedevsaddam/govalidator"
)

type RoleInfoRequest struct {
	Uid           string `json:"uid" valid:"uid"`
	AppId         string `json:"app_id" valid:"app_id"`
	ChannelId     string `json:"channel_id" valid:"channel_id"`
	PlatFormId    string `json:"plat_form_id" valid:"plat_form_id"`
	UserIp        string `json:"user_ip" valid:"user_ip"`
	DistinctId    string `json:"distinctId" valid:"distinctId"`
	RoleId        string `json:"role_id" valid:"role_id"`
	Role          string `json:"role" valid:"role"`
	ServerId      string `json:"server_id" valid:"server_id"`
	ServerName    string `json:"server_name" valid:"server_name"`
	AccountId     string `json:"account_id" valid:"account_id"`
	GameUserLevel string `json:"game_user_level" valid:"game_user_level"`
	GameVipLevel  string `json:"game_vip_level" valid:"game_vip_level"`
}

func RoleInfoVerify(data interface{}, c *gin.Context) map[string][]string {
	rules := govalidator.MapData{
		"role_id":     []string{"required"},
		"role":        []string{"required"},
		"server_id":   []string{"required"},
		"server_name": []string{"required"},
	}
	messages := govalidator.MapData{
		"role_id": []string{
			"required:角色id 为必填项",
		},
		"role": []string{
			"required:角色名称 为必填项",
		},
		"server_id": []string{
			"required:区服id 为必填项",
		},
		"server_name": []string{
			"required:区服名称 为必填项",
		},
	}

	errs := validate(data, rules, messages)
	return errs
}
