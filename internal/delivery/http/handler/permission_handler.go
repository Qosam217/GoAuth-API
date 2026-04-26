package handler

import (
	"strconv"

	"goAuth/internal/domain/service"

	"github.com/gin-gonic/gin"
)

type PermissionHandler struct {
	service *service.PermissionService
}

func NewPermissionHandler(
	service *service.PermissionService,
) *PermissionHandler {
	return &PermissionHandler{service}
}

func (h *PermissionHandler) Create(c *gin.Context) {

	var req struct {
		Resource    string `json:"resource"`
		Action      string `json:"action"`
		Description string `json:"description"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	err := h.service.Create(
		req.Resource,
		req.Action,
		req.Description,
	)

	if err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	c.JSON(201, gin.H{"message": "permission created"})
}

func (h *PermissionHandler) GetAll(c *gin.Context) {

	data, err := h.service.GetAll()
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

	c.JSON(200, data)
}

func (h *PermissionHandler) GetByID(c *gin.Context) {

	id, _ := strconv.Atoi(c.Param("id"))

	data, err := h.service.GetByID(uint(id))
	if err != nil {
		c.JSON(404, gin.H{"error": err.Error()})
		return
	}

	c.JSON(200, data)
}

func (h *PermissionHandler) Update(c *gin.Context) {

	id, _ := strconv.Atoi(c.Param("id"))

	var req struct {
		Description string `json:"description"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	err := h.service.Update(
		uint(id),
		req.Description,
	)

	if err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	c.JSON(200, gin.H{"message": "permission updated"})
}

func (h *PermissionHandler) Delete(c *gin.Context) {

	id, _ := strconv.Atoi(c.Param("id"))

	err := h.service.Delete(uint(id))
	if err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	c.JSON(200, gin.H{"message": "permission deleted"})
}
