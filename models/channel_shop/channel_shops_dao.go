package channel_shop

import (
	"github.com/Adam0120/sdk-uilis/database"
)

// GetByPlatformAndPrice 获取商品
func GetByPlatformAndPrice(platform, price int) ChannelShop {
	m := ChannelShop{}
	database.DB.Model(&ChannelShop{}).Where("platform = ? and price = ?", platform, price).Find(&m)
	return m
}
