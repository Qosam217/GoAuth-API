package repository

import (
	"goAuth/internal/domain/model"
	"goAuth/internal/infrastructure/database"
)

type categoryRepositoryImpl struct{}

func NewCategoryRepository() *categoryRepositoryImpl {
	return &categoryRepositoryImpl{}
}

func (r *categoryRepositoryImpl) Create(category *model.Category) error {
	return database.DB.Create(category).Error
}

func (r *categoryRepositoryImpl) FindAll() ([]model.Category, error) {
	var categories []model.Category

	err := database.DB.Find(&categories).Error

	return categories, err
}

func (r *categoryRepositoryImpl) FindByID(id uint) (*model.Category, error) {
	var category model.Category

	err := database.DB.First(&category, id).Error
	if err != nil {
		return nil, err
	}

	return &category, nil
}

func (r *categoryRepositoryImpl) Update(category *model.Category) error {
	return database.DB.Save(category).Error
}

func (r *categoryRepositoryImpl) Delete(id uint) error {
	return database.DB.Delete(&model.Category{}, id).Error
}
