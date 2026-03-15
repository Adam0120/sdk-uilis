package game_product

import (
	"github.com/Adam0120/sdk-utils/models"
	"time"
)

// GameProductDou  商品
type GameProductDou struct {
	models.BaseModel
	ProductName string `gorm:"column:product_name" db:"product_name" json:"product_name" form:"product_name"` //  产品名称
	SkuId       string `gorm:"column:sku_id" db:"sku_id" json:"sku_id" form:"sku_id"`                         //  产品sku_id
	Price       int64  `gorm:"column:price" db:"price" json:"price" form:"price"`                             //  金额(分)
	GoodsId     int    `gorm:"column:goods_id" db:"goods_id" json:"goods_id" form:"goods_id"`                 //  商品id
	LimitNum    int    `gorm:"column:limit_num" db:"limit_num" json:"limit_num" form:"limit_num"`             //  限购数量 0 不限制
}

func (GameProductDou) TableName() string {
	return "game_product_dou"
}

// GameProduct  商品
type GameProduct struct {
	models.BaseModel
	ProductName   string    `gorm:"column:product_name" db:"product_name" json:"product_name" form:"product_name"`         //  产品名称
	Describe      string    `gorm:"column:describe" db:"describe" json:"describe" form:"describe"`                         //  产品描述
	Price         int64     `gorm:"column:price" db:"price" json:"price" form:"price"`                                     //  金额(分)
	OriginalPrice int64     `gorm:"column:original_price" db:"original_price" json:"original_price" form:"original_price"` //  原价(分)
	Types         int       `gorm:"types" json:"types" form:"types"`                                                       //产品类型
	LimitType     int       `gorm:"limit_type" json:"limit_type" form:"limit_type"`                                        //限购类型:1=不限购;2=日限购;3=周限购:4=月限购;5=永久限购
	LimitNum      int       `gorm:"limit_num" json:"limit_num" form:"limit_num"`                                           //限购数量:0=不限购
	Sort          int       `gorm:"sort" json:"sort" form:"sort"`                                                          //限购数量:0=不限购
	GoodsId       int       `gorm:"column:goods_id" db:"goods_id" json:"goods_id" form:"goods_id"`                         //  金额(分)
	Picture       string    `gorm:"column:picture" db:"picture" json:"picture" form:"picture"`                             //  图片
	DeletedAt     time.Time `gorm:"column:deleted_at" db:"deleted_at" json:"deleted_at" form:"deleted_at"`                 //  删除时间
}

func (GameProduct) TableName() string {
	return "game_product"
}

type GameProductLimit struct {
	models.BaseModel
	RoleId  string `gorm:"column:role_id" db:"role_id" json:"role_id" form:"role_id"`
	GoodsId int    `gorm:"column:goods_id" db:"goods_id" json:"goods_id" form:"goods_id"`
	PayNum  int    `gorm:"column:pay_num" db:"pay_num" json:"pay_num" form:"pay_num"`
}

func (GameProductLimit) TableName() string {
	return "game_product_limit"
}
