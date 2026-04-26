package handler

import (
	"goAuth/internal/domain/service"
	"strconv"

	"github.com/gin-gonic/gin"
)

type VariantHandler struct {
	service *service.VariantService
}

func NewVariantHandler(service *service.VariantService) *VariantHandler {
	return &VariantHandler{service}
}

func (h *VariantHandler) Create(c *gin.Context) {

	var req struct {
		ProductID uint    `json:"product_id" binding:"required"`
		Name      string  `json:"name" binding:"required"`
		Price     float64 `json:"price" binding:"required"`
		Stock     int32   `json:"stock" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	err := h.service.Create(req.ProductID, req.Name, req.Price, req.Stock)
	if err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	c.JSON(201, gin.H{"message": "variant created"})
}

func (h *VariantHandler) GetAll(c *gin.Context) {

	data, err := h.service.GetAll()
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

	c.JSON(200, data)
}

func (h *VariantHandler) GetByID(c *gin.Context) {

	id, _ := strconv.Atoi(c.Param("id"))

	data, err := h.service.GetByID(uint(id))
	if err != nil {
		c.JSON(404, gin.H{"error": "variant not found"})
		return
	}

	c.JSON(200, data)
}

func (h *VariantHandler) Update(c *gin.Context) {

	id, _ := strconv.Atoi(c.Param("id"))

	var req struct {
		Name  string  `json:"name"`
		Price float64 `json:"price"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	err := h.service.Update(uint(id), req.Name, req.Price)
	if err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	c.JSON(200, gin.H{"message": "variant updated"})
}

func (h *VariantHandler) Delete(c *gin.Context) {

	id, _ := strconv.Atoi(c.Param("id"))

	err := h.service.Delete(uint(id))
	if err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	c.JSON(200, gin.H{"message": "variant deleted"})
}

func (h *VariantHandler) UpdateStock(c *gin.Context) {

	id, _ := strconv.Atoi(c.Param("id"))

	var req struct {
		Stock int `json:"stock" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	err := h.service.UpdateStock(uint(id), req.Stock)
	if err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	c.JSON(200, gin.H{"message": "stock updated"})
}
