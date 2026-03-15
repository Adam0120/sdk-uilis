// Package order 存放订单 Model 相关逻辑
package order

import (
	"github.com/Adam0120/sdk-utils/app"
	"github.com/Adam0120/sdk-utils/config"
	"github.com/Adam0120/sdk-utils/database"
	"github.com/Adam0120/sdk-utils/helpers"
	"github.com/Adam0120/sdk-utils/models"

	"github.com/spf13/cast"
	"gorm.io/gorm"
	"net/url"

	"strconv"
	"time"
)

type Order struct {
	models.BaseModel
	// 用户信息
	Uid            uint32 `gorm:"type:int;unsigned;not null"`
	PlatUid        string `gorm:"type:varchar(32);not null"`
	AppId          int    `gorm:"not null"`
	UserIp         string `gorm:""`
	UserDistinctId string `gorm:""`

	BsTradeNo      string    `gorm:"type:varchar(32);uniqueIndex"` // 我方订单号
	ExpirationTime time.Time `gorm:"column:expiration_time;"`      // 订单过期时间
	GoodsId        string    `gorm:"type:varchar(64);"`            // 商品计费点信息
	Rate           int       `gorm:"type:varchar(64);"`            // 商品计费点信息
	// cp方消息
	Role        string `gorm:"type:varchar(64);"`                // 用户在cp方的昵称
	RoleId      string `gorm:"type:varchar(32);"`                // 用户在cp方的id
	AccountId   string `gorm:"type:varchar(64);"`                // 数数上报的用户id
	ServerId    string `gorm:"type:varchar(32);uniqueIndex:S_O"` // 游戏服id
	GoodsName   string `gorm:"type:varchar(64);"`                // 游戏名-商品名
	OutTradeNo  string `gorm:"type:varchar(32);uniqueIndex:S_O"` // 商户订单号，8-32位字符，用于对账用
	Body        string `gorm:"type:text;"`                       // 商品简单描述。（参数中不能包含 % &）
	CpNotify    string `gorm:"type:varchar(191);"`               // cp回调地址（测试服）
	CpExtraInfo string `gorm:"type:varchar(255);"`               // cp回调信息
	// 支付方消息
	TradeState     int    `gorm:"type:int;"`                                 // 订单状态 1:已支付 2:未支付 3 沙盒支付 4:不可退款 7:已退款 9:已关闭
	TradeStateDesc string `gorm:"type:varchar(255);"`                        // 订单状态详情信息
	TradeType      string `gorm:"type:varchar(32);"`                         // 交易类型
	TransactionId  string `gorm:"type:varchar(32);default:null;uniqueIndex"` // 订单ID
	PayTime        string `gorm:"type:varchar(32);"`                         // 支付时间 2022-07-18T14:45:02+08:00
	TotalFee       int    `gorm:"type:int;"`                                 // 订单总价 单位（分）
	PayFee         int    `gorm:"type:int;"`                                 // 支付总价 单位（分）
	ChannelId      string `gorm:"channel_id"`                                //渠道标识
	PayChannel     int    `gorm:"type:int;"`                                 // 支付渠道 1 微信 2 支付宝 3 其他
	RolePayCount   int    `gorm:"type:int;"`                                 // 角色支付次数
}

type OrderNotify struct {
	ID         uint32 `json:"id,omitempty"`
	Uid        uint32 `json:"uid"`
	BsTradeNo  string `json:"bs_trade_no"`  // 我方订单号
	Role       string `json:"role"`         // 用户在cp方的昵称
	ServerId   int    `json:"server_id"`    // 未天发放的区服id
	GoodsName  string `json:"goods_name"`   // 游戏名-商品名
	OutTradeNo string `json:"out_trade_no"` // 商户订单号，8-32位字符，用于对账用
	Body       string `json:"body"`         // 商品简单描述。（参数中不能包含 % &）
	TradeState int    `json:"trade_state"`  // 订单状态 1:已支付 2:未支付 4:不可退款 7:已退款 9:已关闭
	PayTime    string `json:"pay_time"`     // 支付时间 2022-07-18T14:45:02+08:00
	TotalFee   int    `json:"total_fee"`    // 订单总价 单位（分）
	PayFee     int    `json:"pay_fee"`      // 支付总价 单位（分）
	Sign       string `json:"sign"`         // 加密后串
}

func getTableName(bs string) string {
	return "order_" + bs[0:6]
}

func getOrderDb() *gorm.DB {
	return database.DB.Table("order_" + app.TimenowInTimezone().Format("200601"))
}

// GetStringUID 获取 UID 的字符串格式
func (m *Order) GetStringUID() string {
	return cast.ToString(m.Uid)
}

func (m *Order) SetRolePayCount(count int) error {
	return database.DB.Table(getTableName(m.BsTradeNo)).Model(&m).Update("role_role_count", count).Error
}
func (m *Order) Create() error {
	return getOrderDb().Create(&m).Error
}

func (m *Order) Save() error {
	return getOrderDb().Save(&m).Error
}

func (m *Order) UpdateToMap(data map[string]interface{}) error {
	return database.DB.Table(getTableName(m.BsTradeNo)).Model(&m).Updates(data).Error
}

func (m *Order) SubOrderRenew(tid, payTime string) error {
	m.ID = 0
	m.BsTradeNo = CreateBsNo()
	m.CreatedAt = time.Now()
	m.UpdatedAt = time.Now()
	m.ExpirationTime = time.Now().Add(2 * time.Hour)
	m.TransactionId = tid
	m.Rate = 100
	m.CpNotify = ""
	m.CpExtraInfo = ""
	m.OutTradeNo = ""
	m.PayTime = payTime
	m.TradeState = 1
	return getOrderDb().Create(&m).Error
}
func (m *Order) SignParam() string {
	noMap := map[string]string{
		"uid":          strconv.Itoa(int(m.Uid)),
		"bs_trade_no":  m.BsTradeNo,
		"role":         m.Role,
		"role_id":      m.RoleId,
		"server_id":    m.ServerId,
		"goods_name":   m.GoodsName,
		"out_trade_no": m.OutTradeNo,
		"body":         m.Body,
		"extra_info":   m.CpExtraInfo,
		"order_status": strconv.Itoa(m.TradeState),
		"total_fee":    strconv.Itoa(m.TotalFee),
		"pay_fee":      strconv.Itoa(m.PayFee),
		"pay_time":     m.PayTime,
		"sign":         "",
	}
	noMap["sign"] = helpers.Md5String(helpers.SortMapString(noMap) + config.Get(strconv.Itoa(m.AppId)+".secret_key"))
	data := url.Values{}
	data.Add("data", helpers.ToJson(noMap))
	return data.Encode()
}
