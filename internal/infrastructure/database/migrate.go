package database

import "goAuth/internal/domain/model"

func Migrate() {
	DB.AutoMigrate(&model.User{})
}
