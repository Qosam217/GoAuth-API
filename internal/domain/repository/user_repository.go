package repository

import "goAuth/internal/domain/model"

type UserRepository interface {
	Create(user *model.User) error
	FindAll() ([]model.User, error)
	FindByEmail(email string) (*model.User, error)
	FindByID(id int64) (*model.User, error)
	Update(user *model.User) error
	Delete(id int64) error
	UpdateRefreshToken(username string, token string) error
	FindByRefreshToken(token string) (*model.User, error)
	DeleteRefreshToken(username string) error
	AttachRole(userID uint, roleID uint) error
	AttachPermission(userID uint, permissionID uint) error
}
