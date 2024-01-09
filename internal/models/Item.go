package models

import "gorm.io/gorm"

type Item struct {
	gorm.Model
	Quantity int64
	Sku      string
	Price    float64
}
