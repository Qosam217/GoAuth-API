package service

import (
	"errors"
	"goAuth/internal/domain/model"
	"goAuth/internal/domain/repository"
)

type PermissionService struct {
	permissionRepo repository.PermissionRepository
}

func NewPermissionService(
	permissionRepo repository.PermissionRepository,
) *PermissionService {
	return &PermissionService{
		permissionRepo: permissionRepo,
	}
}
func (s *PermissionService) Create(
	resource string,
	action string,
	description string,
) error {

	_, err := s.permissionRepo.FindByResourceAndAction(resource, action)
	if err == nil {
		return errors.New("permission already exists")
	}

	permission := model.Permission{
		Resource:    resource,
		Action:      action,
		Description: description,
	}

	return s.permissionRepo.Create(&permission)
}

func (s *PermissionService) GetAll() ([]model.Permission, error) {
	return s.permissionRepo.FindAll()
}

func (s *PermissionService) GetByID(id uint) (model.Permission, error) {
	return s.permissionRepo.FindById(id)
}

func (s *PermissionService) Update(
	id uint,
	description string,
) error {

	permission, err := s.permissionRepo.FindById(id)
	if err != nil {
		return errors.New("permission not found")
	}

	permission.Description = description

	return s.permissionRepo.Update(&permission)
}

func (s *PermissionService) Delete(id uint) error {

	permission, err := s.permissionRepo.FindById(id)
	if err != nil {
		return errors.New("permission not found")
	}

	return s.permissionRepo.Delete(&permission)
}
