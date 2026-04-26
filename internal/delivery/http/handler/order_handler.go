package handler

import (
	"goAuth/internal/domain/dto"
	"goAuth/internal/domain/service"
	"strconv"

	"github.com/gin-gonic/gin"
)

type OrderHandler struct {
	service *service.OrderService
}

func NewOrderHandler(service *service.OrderService) *OrderHandler {
	return &OrderHandler{service}
}

func (h *OrderHandler) Create(c *gin.Context) {

	userID := uint(c.GetFloat64("user_id"))

	var req dto.CreateOrderRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	var items []service.OrderItemRequest

	for _, item := range req.Items {
		items = append(items, service.OrderItemRequest{
			VariantID: item.VariantID,
			Quantity:  item.Quantity,
		})
	}

	err := h.service.CreateOrder(userID, items)
	if err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	c.JSON(201, gin.H{"message": "order created"})
}

func (h *OrderHandler) GetMyOrders(c *gin.Context) {

	userID := uint(c.GetFloat64("user_id"))

	data, err := h.service.GetUserOrders(userID)
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

	c.JSON(200, data)
}

func (h *OrderHandler) GetByID(c *gin.Context) {

	userID := uint(c.GetFloat64("user_id"))
	id, _ := strconv.Atoi(c.Param("id"))

	data, err := h.service.GetByID(userID, uint(id))
	if err != nil {
		c.JSON(404, gin.H{"error": err.Error()})
		return
	}

	c.JSON(200, data)
}

func (h *OrderHandler) UpdateStatus(c *gin.Context) {

	userID := uint(c.GetFloat64("user_id"))
	id, _ := strconv.Atoi(c.Param("id"))

	var req struct {
		Status string `json:"status"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	err := h.service.UpdateStatus(userID, uint(id), req.Status)
	if err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	c.JSON(200, gin.H{"message": "order updated"})
}

func (h *OrderHandler) Cancel(c *gin.Context) {

	userID := uint(c.GetFloat64("user_id"))
	id, _ := strconv.Atoi(c.Param("id"))

	err := h.service.CancelOrder(userID, uint(id))
	if err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	c.JSON(200, gin.H{"message": "order cancelled"})
}
