package user_access_token

import (
	"github.com/Adam0120/sdk-uilis/database"
	"github.com/Adam0120/sdk-uilis/models"
	"gorm.io/gorm/clause"
)

type UserAccessToken struct {
	models.BaseModel

	OpenId       string `json:"open_id" gorm:"open_id"`
	AccessToken  string `json:"access_token" gorm:"access_token"`
	RefreshToken string `json:"refresh_token" gorm:"refresh_token"`
	ExpiredIn    int64  `json:"expired_in" gorm:"expired_in"`
}

func (u *UserAccessToken) GetByOpenId(openId string) *UserAccessToken {
	database.DB.Where("open_id = ?", openId).Find(u)
	return u
}

func (u *UserAccessToken) CreateOrUpdate() error {
	return database.DB.Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: "open_id"}},
	}).Create(u).Error
}
