package service

import (
	"errors"
	"goAuth/internal/domain/model"
	"goAuth/internal/domain/repository"
)

type RoleService struct {
	roleRepo repository.RoleRepository
}

func NewRoleService(
	roleRepo repository.RoleRepository,
) *RoleService {
	return &RoleService{
		roleRepo: roleRepo,
	}
}

func (s *RoleService) Create(
	actorID uint,
	name string,
	description string,
	level int,
) error {

	actorLevel, err := s.getActorLevel(actorID)
	if err != nil {
		return err
	}

	if level >= actorLevel {
		return errors.New("cannot create equal or higher role")
	}

	_, err = s.roleRepo.FindByName(name)
	if err == nil {
		return errors.New("role already exists")
	}

	role := model.Role{
		Name:        name,
		Description: description,
		Level:       level,
	}

	return s.roleRepo.Create(&role)
}

func (s *RoleService) GetAll() ([]model.Role, error) {
	return s.roleRepo.FindAll()
}

func (s *RoleService) GetByID(id uint) (model.Role, error) {
	return s.roleRepo.FindById(id)
}

func (s *RoleService) Update(
	actorID uint,
	roleId uint,
	description string,
	newLevel int,
) error {

	actorLevel, err := s.getActorLevel(actorID)
	if err != nil {
		return err
	}

	role, err := s.roleRepo.FindById(roleId)
	if err != nil {
		return errors.New("role not found")
	}

	if role.Level >= actorLevel {
		return errors.New("cannot update equal or higher role")
	}

	if newLevel >= actorLevel {
		return errors.New("new level too high")
	}

	role.Description = description
	role.Level = newLevel

	return s.roleRepo.Update(&role)
}

func (s *RoleService) Delete(actorID uint, roleID uint) error {

	actorLevel, err := s.getActorLevel(actorID)
	if err != nil {
		return err
	}

	role, err := s.roleRepo.FindById(roleID)
	if err != nil {
		return errors.New("role not found")
	}

	if role.Level >= actorLevel {
		return errors.New("cannot delete equal or higher role")
	}

	return s.roleRepo.Delete(&role)
}

func (s *RoleService) getActorLevel(actorID uint) (int, error) {
	return s.roleRepo.GetHighestRoleLevel(actorID)
}
