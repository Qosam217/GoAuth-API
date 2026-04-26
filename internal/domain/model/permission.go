package model

import "gorm.io/gorm"

type Permission struct {
	gorm.Model
	Resource    string `gorm:"not null;uniqueIndex;idx_perm"`
	Action      string `gorm:"not null;uniqueIndex;idx_perm"`
	Description string
}
