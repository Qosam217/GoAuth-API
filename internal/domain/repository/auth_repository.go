package repository

import "goAuth/internal/domain/model"

type AuthRepository interface {
	GetUserPermissions(userID uint) ([]model.Permission, error)
}
