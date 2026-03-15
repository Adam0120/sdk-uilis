package game_product

import (
	"github.com/Adam0120/sdk-uilis/database"
	"github.com/Adam0120/sdk-uilis/logger"
	"github.com/Adam0120/sdk-uilis/wtredis"
	"go.uber.org/zap"
	"gorm.io/gorm"
	"time"
)

type GameProductDouDao struct {
	db *gorm.DB
}

func NewGameProductDouDao() *GameProductDouDao {
	return &GameProductDouDao{
		db: database.DB.Model(GameProductDou{}),
	}
}

func (dao *GameProductDouDao) GetBySkuId(skuId string) (m GameProductDou) {
	wtredis.GetToObject("game_product:sku_"+skuId, &m)
	if m.ID > 0 {
		return
	}
	if err := dao.db.Where("sku_id=?", skuId).Find(&m).Error; err != nil {
		logger.Error("sku_id", zap.Error(err))
	} else {
		wtredis.Set("game_product:sku_"+skuId, m, 1*time.Hour)
	}
	return m
}
