package repository

import (
	"goAuth/internal/domain/model"
	"goAuth/internal/infrastructure/database"
)

type variantRepositoryImpl struct{}

func NewVariantRepository() *variantRepositoryImpl {
	return &variantRepositoryImpl{}
}

func (r *variantRepositoryImpl) Create(variant *model.Variant) error {
	return database.DB.Create(variant).Error
}

func (r *variantRepositoryImpl) FindAll() ([]model.Variant, error) {
	var variants []model.Variant
	err := database.DB.Preload("Product").Find(&variants).Error
	return variants, err
}

func (r *variantRepositoryImpl) FindByID(id uint) (*model.Variant, error) {
	var variant model.Variant
	err := database.DB.Preload("Product").First(&variant, id).Error
	if err != nil {
		return nil, err
	}
	return &variant, nil
}

func (r *variantRepositoryImpl) Update(variant *model.Variant) error {
	return database.DB.Save(variant).Error
}

func (r *variantRepositoryImpl) Delete(id uint) error {
	return database.DB.Delete(&model.Variant{}, id).Error
}

func (r *variantRepositoryImpl) UpdateStock(id uint, newStock int) error {
	return database.DB.Model(&model.Variant{}).
		Where("id = ?", id).
		Update("stock", newStock).Error
}
