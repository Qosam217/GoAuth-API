package repository

import "goAuth/internal/domain/model"

type PermissionRepository interface {
	Create(permission *model.Permission) error
	FindByName(name string) (model.Permission, error)
	Update(permission *model.Permission) error
	Delete(permission *model.Permission) error
	FindByResourceAndAction(resource string, action string) (model.Permission, error)
}
