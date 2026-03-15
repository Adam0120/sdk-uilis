package role_info

import (
	"github.com/Adam0120/sdk-uilis/database"
	"github.com/Adam0120/sdk-uilis/models"
	"github.com/spf13/cast"
	"gorm.io/gorm"
	"time"
)

type RoleInfo struct {
	models.BaseModel

	AppId         int            `gorm:"uniqueIndex:uni_uid_appId_serverId"`
	Uid           uint32         `gorm:"default:null;uniqueIndex:uni_uid_appId_serverId"`
	PlatFormId    string         `gorm:""`
	ChannelId     string         `gorm:""`
	ServerId      string         `gorm:"uniqueIndex:uni_uid_appId_serverId"`
	ServerName    string         `gorm:"type:varchar(255);default:null;"`
	RoleId        string         `gorm:"type:int;"`
	Role          string         `gorm:"type:varchar(64);default:null;"`
	FirstPayDate  time.Time      `gorm:"default:null;"`
	LastPayDate   time.Time      `gorm:"default:null;"`
	LastLoginTime time.Time      `gorm:"default:null;"`
	PayTotal      int            `gorm:"default:0"`
	PayCount      int            `gorm:"default:0"`
	DistinctId    string         `gorm:""`
	AccountId     string         `gorm:""`
	GameVipLevel  string         `gorm:""`
	GameUserLevel int            `gorm:""`
	DeletedAt     gorm.DeletedAt `gorm:"index"`
}

func (roleModel *RoleInfo) GetStringUID() string {
	return cast.ToString(roleModel.Uid)
}
func (roleModel *RoleInfo) GetDb() *gorm.DB {
	return database.DB.Table("role_info_" + cast.ToString(roleModel.AppId))
}
