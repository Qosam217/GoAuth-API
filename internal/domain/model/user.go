package model

import "gorm.io/gorm"

type User struct {
	gorm.Model
	Username     string `gorm:"unique"`
	Name         string
	Email        string `gorm:"unique"`
	Password     string
	Roles        []Role       `gorm:"many2many:user_roles;"`
	Permissions  []Permission `gorm:"many2many:user_permissions;"`
	RefreshToken string
}
