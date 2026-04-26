package model

import "gorm.io/gorm"

type Variant struct {
	gorm.Model
	Name      string
	Price     float64
	Stock     int32
	ProductID uint
	Product   Product
}
