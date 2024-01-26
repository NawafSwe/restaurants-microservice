package models

import "gorm.io/gorm"

type Restaurant struct {
	gorm.Model
	Name      string
	MenuItems []MenuItem        `gorm:"foreignKey:restaurant_id"`
	Orders    []RestaurantOrder `gorm:"foreignKey:restaurant_id"`
}
