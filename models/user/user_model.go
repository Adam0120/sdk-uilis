// Package user 存放用户 Model 相关逻辑
package user

import (
	"errors"
	"github.com/Adam0120/sdk-uilis/app"
	"github.com/Adam0120/sdk-uilis/config"
	"github.com/Adam0120/sdk-uilis/database"
	"github.com/Adam0120/sdk-uilis/helpers"
	"github.com/Adam0120/sdk-uilis/models"
	"github.com/Adam0120/sdk-uilis/models/order"
	"github.com/Adam0120/sdk-uilis/wtredis"
	"github.com/spf13/cast"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"time"
)

// User 用户模型
type User struct {
	models.BaseModel

	Uid             uint32    `gorm:"default:null;uniqueIndex"`
	UseUID          uint32    `gorm:"column:use_uid;default:null"`
	Sex             uint8     `gorm:"column:sex;"`
	Pi              string    `gorm:"column:pi;"`
	PlatUid         string    `gorm:"type:varchar(255);default:null;"`
	Name            string    `gorm:"type:varchar(255);default:null;"`
	LoginInfo       string    `gorm:"type:varchar(255);default:null;"`
	Phone           string    `gorm:"type:char(32);default:null;uniqueIndex"`
	Password        string    `gorm:"type:varchar(255)"`
	Birthday        string    `gorm:"type:varchar(255);default:null;"`
	PayTotal        int       `gorm:"default:0;"`
	Subscribe       int       `gorm:"default:0;"`
	PlatId          int       `gorm:"default:1;"`
	PlatFormId      string    `gorm:"default:1;"`
	RegisterChannel string    `gorm:"default:1;"`
	TtChannel       string    `gorm:""`
	LastLoginTime   time.Time `gorm:"default:null;"`
	FirstPayTime    time.Time `gorm:"default:null;"`
	LastPayTime     time.Time `gorm:"default:null;"`
	BanTime         time.Time `gorm:"default:null;"`
	Status          int       `gorm:"default:0;"`
	GameId          int       `gorm:"default:null;"`

	DeletedAt gorm.DeletedAt `gorm:"index"`
}

// GetStringUID 创建用户，通过 User.ID 来判断是否创建成功
func (userModel *User) GetStringUID() string {
	return cast.ToString(userModel.Uid)
}

// Create 创建用户，通过 User.ID 来判断是否创建成功
func (userModel *User) Create() error {
	if userModel.Password != "" {
		userModel.Password = helpers.Md5String(userModel.Password + config.Get("app.pass_salt"))
	}
	userModel.LastLoginTime = app.TimenowInTimezone()
	var num int
	if userModel.PlatUid != "" && !wtredis.Redis.LockLucky(userModel.PlatUid+userModel.PlatUid) {
		return errors.New("注册请求过快，清稍后重试")
	}
DoCreate:
	num++
	userModel.Uid = userModel.SetUid()
	row := database.DB.Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: "uid"}},
	}).Create(&userModel).RowsAffected
	if row == 0 && num < maxCount {
		goto DoCreate
	}
	if num >= maxCount {
		return errors.New("用户创建失败，请稍后再试")
	}
	wtredis.Set("user:"+userModel.GetStringUID(), userModel, time.Hour*24)
	// 添加一个预约用户
	wtredis.Increment("subscribe_total_count")
	return nil
}

// Delete 删除用户
func (userModel *User) Delete() {
	database.DB.Unscoped().Delete(&userModel)
}

// ComparePasswordMd5 密码是否正确
func (userModel *User) ComparePasswordMd5(_password string) bool {
	return helpers.Md5String(_password+config.Get("app.pass_salt")) == userModel.Password
}

func (userModel *User) Save() error {
	err := database.DB.Save(&userModel).Error
	if err == nil {
		wtredis.Set("user:"+userModel.GetStringUID(), userModel, time.Hour*24)
	}
	return err
}

func (userModel *User) SetGameId(lInfo string) error {
	err := database.DB.Model(&userModel).Updates(map[string]interface{}{
		"game_id":          userModel.GameId,
		"plat_form_id":     userModel.PlatFormId,
		"register_channel": userModel.RegisterChannel,
		"last_login_time":  userModel.LastLoginTime,
		"login_info":       lInfo,
	}).Error
	if err == nil {
		wtredis.Set("user:"+userModel.GetStringUID(), userModel, time.Hour*24)
	}
	return err
}

func (userModel *User) SetName() error {
	err := database.DB.Model(&userModel).Update("name", userModel.Name).Error
	if err == nil {
		wtredis.Set("user:"+userModel.GetStringUID(), userModel, time.Hour*24)
	}
	return err
}

func (userModel *User) SetPhone(phone string) error {
	err := database.DB.Model(&userModel).Update("phone", phone).Error
	if err == nil {
		wtredis.Set("user:"+userModel.GetStringUID(), userModel, time.Hour*24)
	}
	return err
}

func (userModel *User) SetPass(pass string) error {
	err := database.DB.Model(&userModel).Update("password", helpers.Md5String(pass+config.Get("app.pass_salt"))).Error
	if err == nil {
		wtredis.Set("user:"+userModel.GetStringUID(), userModel, time.Hour*24)
	}
	return err
}

func (userModel *User) SetUid() uint32 {
	in := wtredis.Redis.GetInBy("SetUid")
	s := helpers.RandInt(uidLength - len(in))
	var uid string
	if len(in) <= 2 {
		uid = in + s
	} else {
		uid = in[:2] + s + in[2:]
	}
	return helpers.StringToInt32(uid)
}

func (userModel *User) GetBirthday(platForm string) string {
	if platForm == "" || config.GetBool("pkg.1024.cloud_auth."+platForm, true) {
		return userModel.Birthday
	}
	return "1990-01-12"
}

func (userModel *User) SetBirthday() error {
	result := database.DB.Model(&User{}).Where("id", userModel.ID).
		Updates(map[string]interface{}{
			"birthday": userModel.Birthday,
			"pi":       userModel.Pi,
			"sex":      userModel.Sex,
		})
	if result.RowsAffected != 0 {
		wtredis.Set("user:"+userModel.GetStringUID(), userModel, time.Hour*24)
	}
	return result.Error
}

// 根据生日获取年龄
func (userModel *User) GetAge() int {
	return GetTimeFromStrDate(userModel.Birthday)
}

// 根据更新最后登录时间
func (userModel *User) UpdateLoginTime(lInfo string) {
	err := database.DB.Model(&userModel).Updates(map[string]interface{}{
		"last_login_time": userModel.LastLoginTime,
		"login_info":      lInfo,
	}).Error
	if err == nil {
		wtredis.Set("user:"+userModel.GetStringUID(), userModel, time.Hour*24)
	}
}

func (userModel *User) CheckAgePayLimit(payAmount int) (err error) {
	if userModel.PlatId != 1 { //渠道用户不限制
		return
	}
	age := userModel.GetAge()
	switch {
	case age >= 18:
		return
	case age < 0:
		return errors.New("根据本应用健康系统限制，用户未实名,不可充值!")
	case age <= 7:
		return getAgeErrMsg("0-7")
	case payAmount > 5000 && age >= 8 && age <= 15:
		return getAgeErrMsg("8-15-1")
	case payAmount > 10000 && age >= 16 && age <= 17:
		return getAgeErrMsg("16-17-1")
	}

	userAmount, err := order.GetUserPayCountByUId(userModel.Uid)
	if err != nil {
		return
	}
	if userAmount+payAmount > 20000 && age >= 8 && age <= 15 {
		return getAgeErrMsg("8-15-2")
	}
	if userAmount+payAmount > 40000 && age >= 16 && age <= 17 {
		return getAgeErrMsg("16-17-2")
	}
	return
}

func getAgeErrMsg(ageOf string) error {
	msg := ""
	switch ageOf {
	case "0-7":
		msg = "根据本应用健康系统限制，您是0-7岁的用户（或游客登陆用户），无法向您提供付费服务，感谢您的理解。"
	case "8-15-1":
		msg = "根据本应用健康系统限制，您是8-15岁的用户，您本次的充值/购买金额不可超过50元，请降低金额后选择更低价值商品。"
	case "8-15-2":
		msg = "根据本应用健康系统限制，您是8-15岁的用户，您本月的充值/购买金额不可超过200元，请于下月重试。"
	case "16-17-1":
		msg = "根据本应用健康系统限制，您是16-17岁的用户，您本次的充值/购买金额不可超过100元，请降低金额后选择更低价值商品。"
	case "16-17-2":
		msg = "根据本应用健康系统限制，您是16-17岁的用户，您本月的充值/购买金额不可超过400元，请于下月重试。"
	default:
		return nil
	}
	return errors.New(msg)
}
