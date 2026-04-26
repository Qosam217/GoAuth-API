package repository

import (
	"goAuth/internal/domain/model"
	"goAuth/internal/infrastructure/database"
)

type roleRepositoryImpl struct{}

func NewRoleRepository() *roleRepositoryImpl {
	return &roleRepositoryImpl{}
}

func (r *roleRepositoryImpl) Create(role *model.Role) error {
	return database.DB.Create(role).Error
}

func (r *roleRepositoryImpl) FindById(id uint) (model.Role, error) {
	var role model.Role
	err := database.DB.First(&role, id).Error
	return role, err
}

func (r *roleRepositoryImpl) FindAll() ([]model.Role, error) {
	var roles []model.Role
	err := database.DB.Find(&roles).Error
	return roles, err
}

func (r *roleRepositoryImpl) Update(role *model.Role) error {
	return database.DB.Save(role).Error
}

func (r *roleRepositoryImpl) Delete(role *model.Role) error {
	return database.DB.Delete(role).Error
}

func (r *roleRepositoryImpl) FindByName(name string) (model.Role, error) {
	var role model.Role
	err := database.DB.Where("name = ?", name).First(&role).Error
	return role, err
}

func (r *roleRepositoryImpl) GetHighestRoleLevel(userID uint) (int, error) {
	var user model.User

	err := database.DB.
		Preload("Roles").
		First(&user, userID).Error
	if err != nil {
		return 0, err
	}

	max := 0
	for _, role := range user.Roles {
		if role.Level > max {
			max = role.Level
		}
	}

	return max, nil
}

func (r *roleRepositoryImpl) AttachPermission(roleID uint, permissionID uint) error {
	var role model.Role
	err := database.DB.First(&role, roleID).Error
	if err != nil {
		return err
	}

	var permission model.Permission
	err = database.DB.First(&permission, permissionID).Error
	if err != nil {
		return err
	}
	return database.DB.Model(&role).Association("Permissions").Append(&permission)
}
