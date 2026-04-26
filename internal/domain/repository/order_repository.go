package repository

import (
	"goAuth/internal/domain/model"

	"gorm.io/gorm"
)

type OrderRepository interface {
	CreateWithTx(tx *gorm.DB, order *model.OrderHeader) error
	FindAllByUser(userID uint) ([]model.OrderHeader, error)
	FindByID(id uint) (*model.OrderHeader, error)
}
