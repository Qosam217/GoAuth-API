package repository

import (
	"goAuth/internal/domain/model"
	"goAuth/internal/infrastructure/database"

	"gorm.io/gorm"
)

type orderRepositoryImpl struct{}

func NewOrderRepository() *orderRepositoryImpl {
	return &orderRepositoryImpl{}
}

func (r *orderRepositoryImpl) CreateWithTx(tx *gorm.DB, order *model.OrderHeader) error {
	return tx.Create(order).Error
}

func (r *orderRepositoryImpl) FindAllByUser(userID uint) ([]model.OrderHeader, error) {
	var orders []model.OrderHeader

	err := database.DB.
		Preload("Details.Variant").
		Where("user_id = ?", userID).
		Find(&orders).Error

	return orders, err
}

func (r *orderRepositoryImpl) FindByID(id uint) (*model.OrderHeader, error) {

	var order model.OrderHeader

	err := database.DB.
		Preload("Details.Variant").
		First(&order, id).Error

	if err != nil {
		return nil, err
	}

	return &order, nil
}
