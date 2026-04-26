package service

import (
	"errors"
	"goAuth/internal/domain/model"
	"goAuth/internal/domain/repository"
)

type VariantService struct {
	repo        repository.VariantRepository
	productRepo repository.ProductRepository
}

func NewVariantService(repo repository.VariantRepository, productRepo repository.ProductRepository) *VariantService {
	return &VariantService{repo, productRepo}
}

func (s *VariantService) Create(productID uint, name string, price float64, stock int32) error {

	if name == "" {
		return errors.New("name is required")
	}

	if price <= 0 {
		return errors.New("price must be greater than 0")
	}

	if stock < 0 {
		return errors.New("stock cannot be negative")
	}

	// 🔥 validasi product
	_, err := s.productRepo.FindByID(productID)
	if err != nil {
		return errors.New("product not found")
	}

	variant := model.Variant{
		ProductID: productID,
		Name:      name,
		Price:     price,
		Stock:     stock,
	}

	return s.repo.Create(&variant)
}

func (s *VariantService) GetAll() ([]model.Variant, error) {
	return s.repo.FindAll()
}

func (s *VariantService) GetByID(id uint) (*model.Variant, error) {
	return s.repo.FindByID(id)
}

func (s *VariantService) Update(id uint, name string, price float64) error {

	variant, err := s.repo.FindByID(id)
	if err != nil {
		return errors.New("variant not found")
	}

	if name != "" {
		variant.Name = name
	}

	if price > 0 {
		variant.Price = price
	}

	return s.repo.Update(variant)
}

func (s *VariantService) Delete(id uint) error {
	return s.repo.Delete(id)
}

func (s *VariantService) UpdateStock(id uint, stock int) error {

	if stock < 0 {
		return errors.New("stock cannot be negative")
	}

	return s.repo.UpdateStock(id, stock)
}
