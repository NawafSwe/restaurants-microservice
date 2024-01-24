package models

import "gorm.io/gorm"

type Restaurant struct {
	gorm.Model
	Name      string
	MenuItems []MenuItem         `gorm:"foreignKey:restaurant_id"`
	Orders    []RestaurantOrders `gorm:"foreignKey:restaurant_id"`
}
