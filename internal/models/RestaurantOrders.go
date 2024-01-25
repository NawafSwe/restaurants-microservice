package models

import "gorm.io/gorm"

type OrderedItems struct {
	gorm.Model
	OrderId         uint `gorm:"column:restaurant_order_id"` // Foreign key to the RestaurantOrders model
	MenuItemId      uint // Foreign key to the MenuItem model
	MenuItem        MenuItem
	Price           float64
	OrderedQuantity int64
}
type RestaurantOrders struct {
	gorm.Model
	RestaurantId uint `gorm:"foreignKey:restaurant_id;constraint:OnUpdate:CASCADE,OnDelete:SET NULL;"` // Foreign key to the Restaurant model
	OrderId      int64
	OrderedItems []OrderedItems `gorm:"foreignKey:restaurant_order_id"`
	Status       string
}
