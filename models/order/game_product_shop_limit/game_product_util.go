package game_product_shop_limit

import (
	"github.com/Adam0120/sdk-uilis/database"
)

func Create(data GameProductShopLimit) error {
	return database.DB.Create(&data).Error
}
