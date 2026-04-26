package model

import "gorm.io/gorm"

type Role struct {
	gorm.Model
	Name        string `gorm:"unique;not null"`
	Description string
	Level       int          `gorm:"not null;index"`
	Permissions []Permission `gorm:"many2many:role_permissions;"`
}
