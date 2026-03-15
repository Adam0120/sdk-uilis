package aliyun

import (
	"errors"
	"github.com/Adam0120/sdk-utils/config"
	"github.com/Adam0120/sdk-utils/logger"
	openapi "github.com/alibabacloud-go/darabonba-openapi/v2/client"
	dysmsapi20170525 "github.com/alibabacloud-go/dysmsapi-20170525/v3/client"
	util "github.com/alibabacloud-go/tea-utils/v2/service"
	"github.com/alibabacloud-go/tea/tea"
	"go.uber.org/zap"
)

var AliyunSMSClient *dysmsapi20170525.Client

func CreateSMSClient() {
	conf := &openapi.Config{
		// 必填，您的 AccessKey ID
		AccessKeyId: tea.String(config.Get("sms.aliyun.access_key_id")),
		// 必填，您的 AccessKey Secret
		AccessKeySecret: tea.String(config.Get("sms.aliyun.access_key_secret")),
	}
	// Endpoint 请参考 https://api.aliyun.com/product/Dypnsapi
	conf.Endpoint = tea.String("dysmsapi.aliyuncs.com")
	var err error
	AliyunSMSClient = &dysmsapi20170525.Client{}
	AliyunSMSClient, err = dysmsapi20170525.NewClient(conf)
	if err != nil {
		logger.Error("SetupAliyunSMS", zap.Error(err))
		panic("SetupAliyunSMSErr")
	}
}

func SendSMS(phone, code string) error {
	sendSmsRequest := &dysmsapi20170525.SendSmsRequest{
		PhoneNumbers:  tea.String(phone),
		SignName:      tea.String(config.GetString("sms.aliyun.sign_name")),
		TemplateCode:  tea.String(config.GetString("sms.aliyun.template_code")),
		TemplateParam: tea.String("{\"verCode\":\"" + code + "\"}"),
	}
	runtime := &util.RuntimeOptions{}
	return func() (_e error) {
		defer func() {
			if r := tea.Recover(recover()); r != nil {
				_e = r
			}
		}()
		_res, _err := AliyunSMSClient.SendSmsWithOptions(sendSmsRequest, runtime)
		if _err != nil {
			return _err
		}
		if *_res.Body.Code == "isv.BUSINESS_LIMIT_CONTROL" {
			return errors.New("短信验证码发送过快，请稍后重试发送")
		}
		return nil
	}()
}
