package channel_shop

type ChannelShop struct {
	ID       uint32 `gorm:"column:id;primaryKey;autoIncrement;" json:"id,omitempty"`
	ShopId   string `json:"shop_id" gorm:"shop_id"`
	Name     string `json:"name" gorm:"name"`
	Des      string `json:"des" gorm:"des"`
	Price    int    `json:"price" gorm:"price"`
	Platform int    `json:"platform" gorm:"platform"`
}
