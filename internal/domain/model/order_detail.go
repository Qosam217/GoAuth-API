package model

import "gorm.io/gorm"

type OrderDetail struct {
	gorm.Model
	OrderID   uint
	VariantID uint
	Variant   Variant
	Quantity  int32
	Price     float64
}
