package service

import (
	"errors"
	"goAuth/internal/domain/model"
	"goAuth/internal/domain/repository"
	"strings"
)

type CategoryService struct {
	categoryRepo repository.CategoryRepository
}

func NewCategoryService(categoryRepo repository.CategoryRepository) *CategoryService {
	return &CategoryService{categoryRepo: categoryRepo}
}

func (s *CategoryService) Create(name string) error {
	if strings.TrimSpace(name) == "" {
		return errors.New("name is required")
	}

	category := model.Category{
		Name: name,
	}

	return s.categoryRepo.Create(&category)
}

func (s *CategoryService) GetAll() ([]model.Category, error) {
	return s.categoryRepo.FindAll()
}

func (s *CategoryService) GetByID(id uint) (*model.Category, error) {
	return s.categoryRepo.FindByID(id)
}

func (s *CategoryService) Update(id uint, name string) error {
	category, err := s.categoryRepo.FindByID(id)
	if err != nil {
		return err
	}

	if strings.TrimSpace(name) == "" {
		return errors.New("name is required")
	}

	return s.categoryRepo.Update(category)
}

func (s *CategoryService) Delete(id uint) error {
	return s.categoryRepo.Delete(id)
}
