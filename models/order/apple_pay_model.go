// Package order 存放订单 Model 相关逻辑
package order

import (
	"github.com/Adam0120/sdk-utils/app"
	"github.com/Adam0120/sdk-utils/database"
	"github.com/Adam0120/sdk-utils/logger"
	"github.com/Adam0120/sdk-utils/models"
	"go.uber.org/zap"
	"time"
)

type ApplePayList struct {
	models.BaseModel
	Uid           uint32    `gorm:"type:int;unsigned;not null"`
	BsTradeNo     string    `gorm:"type:varchar(32);uniqueIndex"`              // 我方订单号
	RoleId        string    `gorm:"type:varchar(32);"`                         // 角色id
	OutTradeNo    string    `gorm:"type:varchar(32);"`                         // 商户订单号，8-32位字符，用于对账用
	TransactionId string    `gorm:"type:varchar(32);default:null;uniqueIndex"` // 订单ID
	PayTime       string    `gorm:"type:varchar(32);"`                         // 支付时间 2022-07-18 14:45:02
	PayFee        int       `gorm:"type:int;"`                                 // 支付总价 单位（分）
	Status        int       `gorm:"type:int;"`                                 // 状态
	NotifyMsg     string    `gorm:"type:varchar(255);"`                        // cp回调信息
	NotifyTime    time.Time `gorm:""`                                          // 支付回调时间 2022-07-18 14:45:02
}

func (m *ApplePayList) TableName() string {
	return "apple_pay_lists"
}

func (m *ApplePayList) Create() error {
	return database.DB.Create(&m).Error
}

func (m *ApplePayList) Save() error {
	return database.DB.Save(&m).Error
}

func GetStateByTransactionId(transactionId string) bool {
	var count int64
	database.DB.Model(ApplePayList{}).Where("transaction_id = ?", transactionId).Count(&count)
	return count > 0
}

func GetByAppleTransactionId(transactionId string) (result ApplePayList) {
	database.DB.Model(ApplePayList{}).Where("transaction_id = ?", transactionId).First(&result)
	return
}

func (m *Order) InsertApplePay() {
	applePay := ApplePayList{
		Uid:           m.Uid,
		RoleId:        m.RoleId,
		BsTradeNo:     m.BsTradeNo,
		OutTradeNo:    m.OutTradeNo,
		TransactionId: m.TransactionId,
		PayTime:       m.PayTime,
		PayFee:        m.PayFee,
		Status:        1,
		NotifyTime:    app.TimenowInTimezone(),
	}
	err := applePay.Create()
	if err != nil {
		logger.Error("InsertApplePay", zap.Error(err), zap.Any("applePay", applePay)) // 记录错误信息
	}
}
