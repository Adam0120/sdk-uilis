// Package order 存放订单 Model 相关逻辑
package order

import (
	"encoding/json"
	"errors"
	"github.com/Adam0120/sdk-uilis/app"
	"github.com/Adam0120/sdk-uilis/config"
	"github.com/Adam0120/sdk-uilis/database"
	"github.com/Adam0120/sdk-uilis/helpers"
	myhttp "github.com/Adam0120/sdk-uilis/http"
	"github.com/Adam0120/sdk-uilis/logger"
	"github.com/Adam0120/sdk-uilis/models"
	"go.uber.org/zap"
	"go.uber.org/zap/buffer"
	"gorm.io/gorm/clause"
	"net/url"
	"strconv"
	"time"
)

type PayRefundList struct {
	models.BaseModel
	Uid           uint32 `gorm:"type:int;unsigned;not null"`
	AppId         int    `gorm:"not null"`
	BsTradeNo     string `gorm:"type:varchar(32);uniqueIndex"`              // 我方订单号
	RoleId        string `gorm:"type:varchar(32);"`                         // 用户在cp方的id
	GoodsName     string `gorm:"type:varchar(64);"`                         // 游戏名-商品名
	OutTradeNo    string `gorm:"type:varchar(32);uniqueIndex:S_O"`          // 商户订单号，8-32位字符，用于对账用
	Status        int    `gorm:"type:int;"`                                 // 订单状态 0:申请退款中 3:已退款未通知游戏 9：通知游戏完成
	TransactionId string `gorm:"type:varchar(32);default:null;uniqueIndex"` // 订单ID
	PayTime       string `gorm:"type:varchar(32);"`                         // 支付时间 2022-07-18T14:45:02+08:00
	RefundTime    string `gorm:"type:varchar(32);"`                         // 退款时间
	TotalFee      int    `gorm:"type:int;"`                                 // 订单总价 单位（分）
	RefundFee     int    `gorm:"type:int;"`                                 // 退款金额 单位（分）
	PlatFormId    string `gorm:"plat_form_id"`                              //渠道标识
	PayChannel    int    `gorm:"type:int;"`                                 // 支付渠道 1 微信 2 支付宝 3 其他
}

func (m *PayRefundList) TableName() string {
	return "order_refund"
}

func (m *PayRefundList) Create() error {
	return database.DB.Clauses(
		clause.OnConflict{
			Columns:   []clause.Column{{Name: "bs_trade_no"}},
			DoUpdates: clause.Assignments(map[string]interface{}{"status": m.Status, "refund_time": m.RefundTime}),
		}).Create(&m).Error
}

func (m *PayRefundList) Save() error {
	return database.DB.Save(&m).Error
}

func (m *Order) PayRefund(status int) error {
	refund := &PayRefundList{
		AppId:         m.AppId,
		Uid:           m.Uid,
		RoleId:        m.RoleId,
		BsTradeNo:     m.BsTradeNo,
		OutTradeNo:    m.OutTradeNo,
		TransactionId: m.TransactionId,
		PayTime:       m.PayTime,
		TotalFee:      m.TotalFee,
		RefundFee:     m.PayFee,
		Status:        status,
		GoodsName:     m.GoodsName,
		PlatFormId:    m.PlatFormId,
		PayChannel:    m.PayChannel,
		RefundTime:    app.TimenowInTimezone().Format(time.DateTime),
	}
	err := refund.PayRefundNotify()
	if err == nil && status == 3 { //退款成功的订单通知研发扣除源玉
		refund.Status = 9
		err = SetStatusByBsOrderId(m.BsTradeNo, 9)
		if err != nil {
			logger.Error("PayRefundErr1", zap.Error(err)) // 记录错误信息
		}
		uri := "https://wt-dx-adm.weitiangame.com/api/sendMessage?flag=1&msg=" + url.QueryEscape(m.GetStringUID()+","+m.RoleId+","+m.BsTradeNo+","+m.GoodsName+","+strconv.Itoa(m.PayFee)+","+refund.RefundTime)
		myhttp.Request().Get(uri)
	}
	err = refund.Create()
	if err != nil {
		logger.Error("PayRefundErr2", zap.Error(err), zap.Any("refund", refund)) // 记录错误信息
	}
	return err
}

type Ref struct {
	Code int    `json:"code"`
	Msg  string `json:"msg"`
}

func (m *PayRefundList) PayRefundNotify() error {
	postData := url.Values{}
	str := buffer.Buffer{}
	t := app.GetStringUnixMilli()
	postData.Add("refundId", m.OutTradeNo)
	postData.Add("roleId", m.RoleId)
	postData.Add("orderId", m.BsTradeNo)
	postData.Add("refundType", strconv.Itoa(m.Status))
	postData.Add("money", strconv.Itoa(m.RefundFee))
	postData.Add("timestamp", t)

	str.AppendString(m.OutTradeNo)
	str.AppendString(m.RoleId)
	str.AppendString(strconv.Itoa(m.Status))
	str.AppendString(strconv.Itoa(m.RefundFee))
	str.AppendString(t)
	str.AppendString(config.GetString(strconv.Itoa(m.AppId) + ".refund_key"))
	postData.Add("sign", helpers.ToUpper(helpers.Md5String(str.String())))
	post, err := myhttp.FormRequest().SetBody(postData.Encode()).Post(config.GetString(strconv.Itoa(m.AppId) + ".refund_url"))
	if err != nil {
		return err
	}
	var ref Ref
	err = json.Unmarshal(post.Body(), &ref)
	if err != nil {
		return err
	}
	if ref.Code != 200 {
		return errors.New(ref.Msg)
	}
	return nil
}
