package model

import "gorm.io/gorm"

type OrderHeader struct {
	gorm.Model
	UserID     uint
	TotalPrice float64
	Status     string
	Details    []OrderDetail `gorm:"foreignKey:OrderID"`
}
