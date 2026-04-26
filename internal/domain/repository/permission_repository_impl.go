package repository

import (
	"goAuth/internal/domain/model"
	"goAuth/internal/infrastructure/database"
)

type PermissionRepositoryImpl struct{}

func NewPermissionRepository() *PermissionRepositoryImpl {
	return &PermissionRepositoryImpl{}
}

func (r *PermissionRepositoryImpl) Create(permission *model.Permission) error {
	return database.DB.Create(permission).Error
}

func (r *PermissionRepositoryImpl) FindByName(name string) (model.Permission, error) {
	var permission model.Permission
	err := database.DB.Where("name = ?", name).First(&permission).Error
	return permission, err
}

func (r *PermissionRepositoryImpl) Update(permission *model.Permission) error {
	return database.DB.Save(permission).Error
}

func (r *PermissionRepositoryImpl) Delete(permission *model.Permission) error {
	return database.DB.Delete(permission).Error
}

func (r *PermissionRepositoryImpl) FindByResourceAndAction(resource string, action string) (model.Permission, error) {
	var permission model.Permission
	err := database.DB.Where("resource = ? AND action = ?", resource, action).First(&permission).Error
	return permission, err
}
