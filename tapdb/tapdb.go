package tapdb

import (
	"github.com/Adam0120/sdk-utils/config"
	myhttp "github.com/Adam0120/sdk-utils/http"
	"github.com/Adam0120/sdk-utils/logger"
	"go.uber.org/zap"
	"strconv"
)

//api:tapdb

type OrderReq struct {
	Name       string `json:"name"`
	ClientId   string `json:"client_id"`
	UserId     string `json:"user_id"`
	Type       string `json:"type"`
	Properties Properties
}

type Properties struct {
	Ip                    string `json:"ip"`
	OrderId               string `json:"order_id"`
	Amount                int    `json:"amount"`
	VirtualCurrencyAmount int    `json:"virtual_currency_amount"`
	CurrencyType          string `json:"currency_type"`
	Product               string `json:"product"`
	Payment               string `json:"payment"`
}

// 付费成功事件上报
// https://www.tapdb.com/help/api#event
func ChargeEvent(appid, uid, orderId, ip, product, payment string, amount int) {
	if !config.GetBool(appid + ".tapdb.open") {
		return
	}
	data := `{
  "name": "charge",
  "client_id": "` + config.Get(appid+".tapdb.appid") + `",
  "user_id": "` + uid + `",
  "type": "track",
  "properties": {
    "ip": "` + ip + `",
    "order_id": "` + orderId + `",
    "amount": ` + strconv.Itoa(amount) + `,
    "virtual_currency_amount": ` + strconv.Itoa(amount) + `,
    "currency_type": "CNY",
    "product": "` + product + `",
    "payment": "` + payment + `"
  }
}`
	_, err := myhttp.JsonRequest().SetBody(data).Post("https://e.tapdb.net/v2/event")
	if err != nil {
		logger.Error("tapdbChargeEventEerror",
			zap.Error(err),
			zap.String("data", data))
		return
	}
}
