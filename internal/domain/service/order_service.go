package service

import (
	"errors"
	"goAuth/internal/domain/model"
	"goAuth/internal/domain/repository"
	"goAuth/internal/infrastructure/database"

	"gorm.io/gorm/clause"
)

type OrderService struct {
	orderRepo   repository.OrderRepository
	variantRepo repository.VariantRepository
}

type OrderItemRequest struct {
	VariantID uint
	Quantity  int32
}

func NewOrderService(oRepo repository.OrderRepository, vRepo repository.VariantRepository) *OrderService {
	return &OrderService{oRepo, vRepo}
}

func (s *OrderService) CreateOrder(userID uint, items []OrderItemRequest) error {

	tx := database.DB.Begin()

	var total float64
	var details []model.OrderDetail

	for _, item := range items {

		var variant model.Variant

		// 🔥 LOCK row (prevent race condition)
		err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			First(&variant, item.VariantID).Error

		if err != nil {
			tx.Rollback()
			return errors.New("variant not found")
		}

		if variant.Stock < item.Quantity {
			tx.Rollback()
			return errors.New("insufficient stock")
		}

		// kurangi stock
		variant.Stock -= item.Quantity
		if err := tx.Save(&variant).Error; err != nil {
			tx.Rollback()
			return err
		}

		price := float64(item.Quantity) * variant.Price
		total += price

		details = append(details, model.OrderDetail{
			VariantID: item.VariantID,
			Quantity:  item.Quantity,
			Price:     variant.Price,
		})
	}

	order := model.OrderHeader{
		UserID:     userID,
		TotalPrice: total,
		Details:    details,
	}

	if err := s.orderRepo.CreateWithTx(tx, &order); err != nil {
		tx.Rollback()
		return err
	}

	return tx.Commit().Error
}

func (s *OrderService) GetUserOrders(userID uint) ([]model.OrderHeader, error) {
	return s.orderRepo.FindAllByUser(userID)
}

func (s *OrderService) GetByID(userID uint, orderID uint) (*model.OrderHeader, error) {

	order, err := s.orderRepo.FindByID(orderID)
	if err != nil {
		return nil, errors.New("order not found")
	}

	// 🔥 penting: pastikan hanya owner yang bisa akses
	if order.UserID != userID {
		return nil, errors.New("unauthorized access")
	}

	return order, nil
}

func (s *OrderService) UpdateStatus(userID uint, orderID uint, status string) error {

	order, err := s.orderRepo.FindByID(orderID)
	if err != nil {
		return errors.New("order not found")
	}

	if order.UserID != userID {
		return errors.New("unauthorized")
	}

	order.Status = status

	return database.DB.Save(order).Error
}

func (s *OrderService) CancelOrder(userID uint, orderID uint) error {

	tx := database.DB.Begin()

	order, err := s.orderRepo.FindByID(orderID)
	if err != nil {
		tx.Rollback()
		return errors.New("order not found")
	}

	if order.UserID != userID {
		tx.Rollback()
		return errors.New("unauthorized")
	}

	if order.Status == "cancelled" {
		tx.Rollback()
		return errors.New("already cancelled")
	}

	// 🔥 restore stock
	for _, d := range order.Details {

		var variant model.Variant

		err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			First(&variant, d.VariantID).Error

		if err != nil {
			tx.Rollback()
			return err
		}

		variant.Stock += d.Quantity

		if err := tx.Save(&variant).Error; err != nil {
			tx.Rollback()
			return err
		}
	}

	order.Status = "cancelled"

	if err := tx.Save(order).Error; err != nil {
		tx.Rollback()
		return err
	}

	return tx.Commit().Error
}
