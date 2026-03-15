package game_product

import (
	"github.com/Adam0120/sdk-utils/database"
	"gorm.io/gorm"
)

type GameProductLimitDao struct {
	db *gorm.DB
}

func NewGameProductLimitDao() *GameProductLimitDao {
	return &GameProductLimitDao{
		db: database.DB.Model(GameProductLimit{}),
	}
}

// CheckPayLimitByRoleId 更具商品查询数据
func (dao *GameProductLimitDao) CheckPayLimitByRoleId(roleId string, goodsId, limit int) bool {
	if limit == 0 {
		return false
	}
	m := GameProductLimit{}
	dao.db.Where("role_id=? and goods_id=?", roleId, goodsId).Find(&m)
	if m.ID == 0 {
		err := dao.db.Create(&GameProductLimit{
			RoleId:  roleId,
			GoodsId: goodsId,
			PayNum:  0,
		}).Error
		if err != nil {
			return true
		}
		return false
	}
	if m.PayNum >= limit {
		return true
	}
	return false
}

func (dao *GameProductLimitDao) InnerLimit(roleId string, goodsId int) {
	dao.db.Where("role_id=? and goods_id=?", roleId, goodsId).Update("pay_num", gorm.Expr("pay_num + ?", 1))
}
