package models

import "gorm.io/gorm"

type OrderedItems struct {
	gorm.Model
	OrderId         uint     `gorm:"column:order_id"`                                              // Foreign key to the RestaurantOrders model
	MenuItem        MenuItem `gorm:"foreignKey:ID;constraint:OnUpdate:CASCADE,OnDelete:SET NULL;"` // Foreign key to the MenuItem model
	Price           float64
	OrderedQuantity int64
}
type RestaurantOrders struct {
	gorm.Model
	RestaurantId uint `gorm:"foreignKey:Restaurant;constraint:OnUpdate:CASCADE,OnDelete:SET NULL;"` // Foreign key to the Restaurant model
	OrderId      int64
	OrderedItems []OrderedItems `gorm:"foreignKey:OrderId"`
	Status       string
}
