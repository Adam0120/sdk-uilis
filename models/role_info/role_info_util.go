package role_info

import (
	"errors"
	"github.com/Adam0120/sdk-utils/app"
	"github.com/Adam0120/sdk-utils/logger"
	"github.com/spf13/cast"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

func UpPayDate(uid uint32, appId int, serverId string, payFee int) (role RoleInfo) {
	role, err := Find(uid, appId, serverId)
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		logger.LogIf(err)
		return
	}
	if role.ID <= 0 {
		return
	}
	t := app.TimenowInTimezone()
	if role.FirstPayDate.IsZero() {
		role.FirstPayDate = t
	}
	role.PayTotal += payFee
	role.PayCount += 1
	role.LastPayDate = t
	err = role.GetDb().Model(&role).
		Updates(map[string]interface{}{
			"first_pay_date": role.FirstPayDate,
			"last_pay_date":  t,
			"pay_total":      role.PayTotal,
			"pay_count":      role.PayCount,
		}).Error
	if err != nil {
		logger.Error("UpPayDate", zap.Error(err))
	}
	return
}

func Find(uid uint32, appId int, serverId string) (role RoleInfo, err error) {
	role.AppId = appId
	err = role.GetDb().Where("app_id = ? and uid = ? and server_id = ?", appId, uid, serverId).Find(&role).Error
	return
}

func FindRoleId(roleId, appId string) (role RoleInfo, err error) {
	role.AppId = cast.ToInt(appId)
	err = role.GetDb().Where("role_id = ?", roleId).Find(&role).Error
	return
}
