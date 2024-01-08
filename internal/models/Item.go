package models

import "gorm.io/gorm"

type Item struct {
	gorm.Model
	quantity int32
	Sku      string
	Price    float64
}
