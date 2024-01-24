package models

import "gorm.io/gorm"

type MenuItem struct {
	gorm.Model
	RestaurantId uint `gorm:"column:restaurant_id"` // Foreign key to the Restaurant model
	Quantity     int64
	Sku          string
	Price        float64
	IsAvailable  bool
}
