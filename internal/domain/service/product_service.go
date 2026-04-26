package service

import (
	"errors"
	"goAuth/internal/domain/model"
	"goAuth/internal/domain/repository"
)

type ProductService struct {
	repo         repository.ProductRepository
	categoryRepo repository.CategoryRepository
}

func NewProductService(repo repository.ProductRepository, catRepo repository.CategoryRepository) *ProductService {
	return &ProductService{repo, catRepo}
}

func (s *ProductService) Create(name string, categoryID uint) error {

	if name == "" {
		return errors.New("name is required")
	}

	// 🔥 validasi category harus ada
	_, err := s.categoryRepo.FindByID(categoryID)
	if err != nil {
		return errors.New("category not found")
	}

	product := model.Product{
		Name:       name,
		CategoryID: categoryID,
	}

	return s.repo.Create(&product)
}

func (s *ProductService) GetAll() ([]model.Product, error) {
	return s.repo.FindAll()
}

func (s *ProductService) GetByID(id uint) (*model.Product, error) {
	return s.repo.FindByID(id)
}

func (s *ProductService) Update(id uint, name string, categoryID uint) error {

	product, err := s.repo.FindByID(id)
	if err != nil {
		return errors.New("product not found")
	}

	if name != "" {
		product.Name = name
	}

	if categoryID != 0 {
		_, err := s.categoryRepo.FindByID(categoryID)
		if err != nil {
			return errors.New("category not found")
		}
		product.CategoryID = categoryID
	}

	return s.repo.Update(product)
}

func (s *ProductService) Delete(id uint) error {
	return s.repo.Delete(id)
}
