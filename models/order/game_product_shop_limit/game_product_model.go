package game_product_shop_limit

import (
	"time"
)

type GameProductShopLimit struct {
	ID        int64     `gorm:"column:id;primaryKey;autoIncrement;" json:"id,omitempty"`
	RoleId    string    `gorm:"column:role_id" json:"role_id" form:"role_id"`
	GoodsId   int64     `gorm:"column:goods_id" json:"goods_id" form:"goods_id"`
	Uid       uint32    `gorm:"column:uid" json:"uid" form:"uid"`
	PayNum    int64     `gorm:"column:pay_num" json:"pay_num" form:"pay_num"`
	CreatedAt time.Time `gorm:"column:created_at" json:"created_at" form:"created_at"`
	UpdatedAt time.Time `gorm:"column:updated_at" json:"updated_at" form:"updated_at"`
}

func (GameProductShopLimit) TableName() string {
	return "game_product_shop_limit"
}
