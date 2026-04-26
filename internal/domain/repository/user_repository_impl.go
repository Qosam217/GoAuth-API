package repository

import (
	"goAuth/internal/domain/model"
	"goAuth/internal/infrastructure/database"
)

type userRepositoryImpl struct{}

func NewUserRepository() *userRepositoryImpl {
	return &userRepositoryImpl{}
}

func (r *userRepositoryImpl) Create(user *model.User) error {
	return database.DB.Create(user).Error
}

func (r *userRepositoryImpl) FindAll() ([]model.User, error) {
	var users []model.User
	err := database.DB.Find(&users).Error
	return users, err
}

func (r *userRepositoryImpl) FindByEmail(email string) (*model.User, error) {
	var user model.User
	err := database.DB.Where("email = ?", email).First(&user).Error
	return &user, err
}

func (r *userRepositoryImpl) FindByID(id int64) (*model.User, error) {
	var user model.User
	err := database.DB.First(&user, id).Error
	return &user, err
}

func (r *userRepositoryImpl) Update(user *model.User) error {
	return database.DB.Save(user).Error
}

func (r *userRepositoryImpl) Delete(id int64) error {
	return database.DB.Delete(&model.User{}, id).Error
}

func (r *userRepositoryImpl) UpdateRefreshToken(username string, token string) error {
	return database.DB.Model(&model.User{}).Where("username = ?", username).Update("refresh_token", token).Error
}

func (r *userRepositoryImpl) FindByRefreshToken(token string) (*model.User, error) {
	var user model.User
	err := database.DB.Where("refresh_token = ?", token).First(&user).Error
	return &user, err
}

func (r *userRepositoryImpl) DeleteRefreshToken(username string) error {
	return database.DB.Model(&model.User{}).
		Where("username = ?", username).
		Update("refresh_token", "").Error
}

func (r *userRepositoryImpl) AttachRole(userID uint, roleID uint) error {
	var user model.User
	err := database.DB.First(&user, userID).Error
	if err != nil {
		return err
	}

	var role model.Role
	err = database.DB.First(&role, roleID).Error
	if err != nil {
		return err
	}

	return database.DB.Model(&user).Association("Roles").Append(&role)
}

func (r *userRepositoryImpl) AttachPermission(userID uint, permissionID uint) error {
	var user model.User
	err := database.DB.First(&user, userID).Error
	if err != nil {
		return err
	}

	var permission model.Permission
	err = database.DB.First(&permission, permissionID).Error
	if err != nil {
		return err
	}

	return database.DB.Model(&user).Association("Permissions").Append(&permission)
}
