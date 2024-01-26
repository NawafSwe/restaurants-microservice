package models

import "gorm.io/gorm"

type OrderedItems struct {
	gorm.Model
	OrderId         uint `gorm:"column:restaurant_order_id"` // Foreign key to the RestaurantOrder model
	MenuItemId      uint // Foreign key to the MenuItem model
	MenuItem        MenuItem
	Price           float64
	OrderedQuantity int64
}
type RestaurantOrder struct {
	gorm.Model
	RestaurantId uint `gorm:"foreignKey:restaurant_id;constraint:OnUpdate:CASCADE,OnDelete:SET NULL;"` // Foreign key to the Restaurant model
	// TODO: should we consider this order id is the main forging key as we want to depend on it between the communication between the restaurant and order microservices
	OrderId      int64          // Foreign Key of the original order recorded in the order microservice
	OrderedItems []OrderedItems `gorm:"foreignKey:restaurant_order_id"`
	Status       string
	// TODO: grand total is missing here
}
