package order

import (
	"errors"
	"github.com/Adam0120/sdk-utils/app"
	"github.com/Adam0120/sdk-utils/database"
	"github.com/Adam0120/sdk-utils/helpers"
	"github.com/Adam0120/sdk-utils/wtredis"
	"go.uber.org/zap/buffer"
)

func IsBsNoExist(bsNo string) bool {
	var count int64
	database.DB.Table(getTableName(bsNo)).Where("bs_trade_no = ?", bsNo).Count(&count)
	return count > 0
}

func GetByBsTradeNoId(bsTradeNo string) (m Order, err error) {
	if len(bsTradeNo) < 15 {
		err = errors.New("bs_trade_no error")
		return
	}
	err = database.DB.Table(getTableName(bsTradeNo)).Where("bs_trade_no = ?", bsTradeNo).Find(&m).Error
	return
}

// 查询今日支付切支付的总数量
func GetByTodayUid(uid uint32) (count int64) {
	getOrderDb().Where("uid = ? and trade_state = 1 AND pay_channel=3 AND DATE(created_at) = CURDATE()", uid).Count(&count)
	return
}
func UpdateServerOrderInfo(bsTradeNo, outNo, exInfo string) (err error) {
	if len(bsTradeNo) < 15 {
		err = errors.New("bs_trade_no error")
		return
	}
	err = database.DB.Table(getTableName(bsTradeNo)).
		Where("bs_trade_no = ?", bsTradeNo).
		Updates(map[string]interface{}{
			"out_trade_no":  outNo,
			"cp_extra_info": exInfo,
		}).Error
	return
}

func GetByServerIdAndOutNo(serverId, outNo string) (m Order) {
	getOrderDb().Where("server_id = ? and out_trade_no = ?", serverId, outNo).Find(&m)
	return
}

func GetByTransactionId(transactionId string) (m Order) {
	database.DB.Where("transaction_id = ?", transactionId).Find(&m)
	return
}

func SetCpNotifyByBsOrderId(bsTradeNo string) error {
	return database.DB.Table(getTableName(bsTradeNo)).
		Where("bs_trade_no = ?", bsTradeNo).
		Update("cp_notify", "1").
		Error
}

func SetStatusByBsOrderId(bsTradeNo string, status int) error {
	return database.DB.Table(getTableName(bsTradeNo)).Where("bs_trade_no = ?", bsTradeNo).Update("trade_state", status).Error
}

func CreateBsNo() string {
	p := helpers.RandInt(4)
	str := buffer.Buffer{}
	str.AppendString(app.TimenowInTimezone().Format("20060102150405"))
	str.AppendString(p[:2])
	str.AppendString(wtredis.Redis.GetInBy("CreateBsNo"))
	str.AppendString(p[2:])
	return str.String()
}

type Amount struct {
	Fee int `json:"fee"`
}

func GetUserPayCountByUId(uid uint32) (int, error) {
	var amount Amount
	err := getOrderDb().Select("SUM(pay_fee) as fee").Where("uid = ? and trade_state = ?", uid, 1).Scan(&amount).Error
	return amount.Fee, err
}
