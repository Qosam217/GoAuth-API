package repository

import "goAuth/internal/domain/model"

type VariantRepository interface {
	Create(variant *model.Variant) error
	FindAll() ([]model.Variant, error)
	FindByID(id uint) (*model.Variant, error)
	Update(variant *model.Variant) error
	Delete(id uint) error
	UpdateStock(id uint, newStock int) error
}
