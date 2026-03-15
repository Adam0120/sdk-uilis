package user

import (
	"github.com/Adam0120/sdk-utils/app"
	"github.com/Adam0120/sdk-utils/database"
	"github.com/Adam0120/sdk-utils/helpers"
	"github.com/Adam0120/sdk-utils/logger"
	"github.com/Adam0120/sdk-utils/wtredis"
	"go.uber.org/zap"
	"time"
)

var (
	uidLength = 9
	maxCount  = 5
)

func IsNameExist(name string) bool {
	var count int64
	database.DB.Model(User{}).Where("name = ?", name).Count(&count)
	return count > 0
}

// IsPhoneExist 判断手机号已被注册
func IsPhoneExist(phone string) bool {
	var count int64
	database.DB.Model(User{}).Where("phone = ?", phone).Count(&count)
	return count > 0
}

// IsUidExist 判断用户UID是否存在
func IsUidExist(uid string) bool {
	var count int64
	database.DB.Model(User{}).Where("uid = ?", uid).Count(&count)
	return count > 0
}

// GetByPhone 通过手机号来获取用户
func GetByPhone(phone string) (userModel User) {
	database.DB.Where("phone = ?", phone).Find(&userModel)
	return
}

// GetByPlatId 通过PlatId 和 channel 来获取用户
func GetByPlatId(platUid, channel string) (userModel User) {
	platId := GetChannelId(channel)
	database.DB.Where("plat_id = ? and plat_uid = ?", platId, platUid).First(&userModel)
	userModel.PlatId = platId
	return
}

// GetChannelId 通过子渠道获取渠道号
func GetChannelId(cId string) int {
	id := helpers.StringToInt(cId)
	if id < 50 && id >= 4 {
		return id
	}
	return 1
}

// Get 通过 ID 获取用户
func Get(idstr string) (userModel User) {
	database.DB.Where("id", idstr).Find(&userModel)
	return
}

// GetByUid 通过 Uid 来获取用户
func GetByUid(uid string) (userModel User) {
	wtredis.GetToObject("user:"+uid, &userModel)
	if userModel.ID > 0 {
		return
	}
	database.DB.Where("uid = ?", uid).First(&userModel)
	if len(userModel.Password) >= 8 {
		userModel.Password = userModel.Password[:8]
	}
	wtredis.Set("user:"+uid, &userModel, time.Hour*24)
	return
}

func GetTimeFromStrDate(date string) (age int) {
	if date == "" {
		return -1
	}
	const shortForm = "2006-01-02"
	d, err := time.Parse(shortForm, date)
	if err != nil {
		return -1
	}
	age = time.Now().Year() - d.Year()
	if int(time.Now().Month()) < int(d.Month()) {
		age--
	}
	return
}

func UpdatePayTime(uid string, payFee int, payTime string) User {
	userModel := GetByUid(uid)
	ptime := app.DateToTime(payTime)
	if userModel.LastPayTime.Sub(ptime).Seconds() == 0 {
		return userModel
	}
	if userModel.FirstPayTime.IsZero() {
		userModel.FirstPayTime = ptime
	}
	userModel.LastPayTime = ptime
	userModel.PayTotal += payFee
	err := database.DB.Model(&userModel).
		Updates(map[string]interface{}{
			"first_pay_time": userModel.FirstPayTime,
			"last_pay_time":  userModel.LastPayTime,
			"pay_total":      userModel.PayTotal,
		}).
		Error
	if err == nil {
		wtredis.Set("user:"+uid, userModel, time.Hour*24)
	} else {
		logger.Error("UpdatePayTime:", zap.Error(err))
	}
	return userModel
}
