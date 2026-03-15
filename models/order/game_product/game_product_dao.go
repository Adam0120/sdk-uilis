package game_product

import (
	"github.com/Adam0120/sdk-utils/database"
	"github.com/Adam0120/sdk-utils/logger"
	"github.com/Adam0120/sdk-utils/wtredis"
	"go.uber.org/zap"
	"gorm.io/gorm"
	"strconv"
	"time"
)

type GameProductDao struct {
	db *gorm.DB
}

func NewGameProductDao() *GameProductDao {
	return &GameProductDao{
		db: database.DB.Model(GameProduct{}),
	}
}

// GetByGoodsId 更具商品查询数据
func (dao *GameProductDao) GetByGoodsId(goodsId int) (m GameProduct) {
	wtredis.GetToObject("game_product:details_"+strconv.Itoa(goodsId), &m)
	if m.ID > 0 {
		return
	}
	if err := dao.db.Where("goods_id=?", goodsId).First(&m).Error; err != nil {
		logger.Error("GetByGoodsId", zap.Error(err))
	}
	wtredis.Set("game_product:details_"+strconv.Itoa(goodsId), m, 1*time.Hour)
	return m
}
