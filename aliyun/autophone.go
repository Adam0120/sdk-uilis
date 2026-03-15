package aliyun

import (
	"errors"
	"github.com/Adam0120/sdk-utils/config"
	"github.com/Adam0120/sdk-utils/logger"
	openapi "github.com/alibabacloud-go/darabonba-openapi/v2/client"
	dypnsapi20170525 "github.com/alibabacloud-go/dypnsapi-20170525/v2/client"
	util "github.com/alibabacloud-go/tea-utils/v2/service"
	"github.com/alibabacloud-go/tea/tea"
	"go.uber.org/zap"
	"net/http"
	"strconv"
)

var AliGetMobilClient *dypnsapi20170525.Client

func CreateMobilClient() {
	conf := &openapi.Config{
		AccessKeyId:     tea.String(config.Get("sms.aliyun.access_key_id")),
		AccessKeySecret: tea.String(config.Get("sms.aliyun.access_key_secret")),
	}
	// Endpoint 请参考 https://api.aliyun.com/product/Dypnsapi
	conf.Endpoint = tea.String("dypnsapi.aliyuncs.com")
	_result := &dypnsapi20170525.Client{}
	_result, err := dypnsapi20170525.NewClient(conf)
	if err != nil {
		panic("初始化阿里云一键登录错误")
	}
	AliGetMobilClient = _result
}

func GetMobileRequest(token string) (string, error) {
	getMobileRequest := &dypnsapi20170525.GetMobileRequest{
		AccessToken: tea.String(token),
	}
	runtime := &util.RuntimeOptions{}
	result, err := AliGetMobilClient.GetMobileWithOptions(getMobileRequest, runtime)
	if err != nil {
		return "", err
	}
	statusCode := tea.Int32Value(result.StatusCode)
	if statusCode != http.StatusOK {
		logger.Error("GetMobileRequestErr", zap.Int32("code", statusCode))
		return "", errors.New(strconv.Itoa(int(statusCode)))
	}
	if tea.StringValue(result.Body.Code) != "OK" {
		logger.Error("GetMobileRequestErr", zap.String("code", tea.StringValue(result.Body.Code)), zap.String("message", tea.StringValue(result.Body.Message)))
		return "", errors.New(tea.StringValue(result.Body.Message))
	}
	return tea.StringValue(result.Body.GetMobileResultDTO.Mobile), nil
}
