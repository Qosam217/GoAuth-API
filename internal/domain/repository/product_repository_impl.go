package repository

import (
	"goAuth/internal/domain/model"
	"goAuth/internal/infrastructure/database"
)

type productRepositoryImpl struct{}

func NewProductRepository() *productRepositoryImpl {
	return &productRepositoryImpl{}
}

func (r *productRepositoryImpl) Create(product *model.Product) error {
	return database.DB.Create(product).Error
}

func (r *productRepositoryImpl) FindAll() ([]model.Product, error) {
	var products []model.Product
	err := database.DB.Preload("Category").Find(&products).Error
	return products, err
}

func (r *productRepositoryImpl) FindByID(id uint) (*model.Product, error) {
	var product model.Product
	err := database.DB.Preload("Category").First(&product, id).Error
	if err != nil {
		return nil, err
	}
	return &product, nil
}

func (r *productRepositoryImpl) Update(product *model.Product) error {
	return database.DB.Save(product).Error
}

func (r *productRepositoryImpl) Delete(id uint) error {
	return database.DB.Delete(&model.Product{}, id).Error
}
