package repository

import "goAuth/internal/domain/model"

type RoleRepository interface {
	Create(role *model.Role) error
	FindById(id uint) (model.Role, error)
	FindAll() ([]model.Role, error)
	Update(role *model.Role) error
	Delete(role *model.Role) error
	FindByName(name string) (model.Role, error)
	GetHighestRoleLevel(userID uint) (int, error)
	AttachPermission(roleID uint, permissionID uint) error
}
