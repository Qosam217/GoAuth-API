package handler

import (
	"goAuth/internal/domain/service"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type RoleHandler struct {
	service *service.RoleService
}

func NewRoleHandler(
	service *service.RoleService,
) *RoleHandler {
	return &RoleHandler{service}
}

func (h *RoleHandler) Create(c *gin.Context) {

	var req struct {
		Name        string `json:"name"`
		Description string `json:"description"`
		Level       int    `json:"level"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	userIDVal, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized!"})
		c.Abort()
		return
	}

	actorID := userIDVal.(uint)

	err := h.service.Create(
		actorID,
		req.Name,
		req.Description,
		req.Level,
	)

	if err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	c.JSON(201, gin.H{"message": "role created"})
}

func (h *RoleHandler) GetAll(c *gin.Context) {

	data, err := h.service.GetAll()
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

	c.JSON(200, data)
}

func (h *RoleHandler) GetByID(c *gin.Context) {

	id, _ := strconv.Atoi(c.Param("id"))

	data, err := h.service.GetByID(uint(id))
	if err != nil {
		c.JSON(404, gin.H{"error": err.Error()})
		return
	}

	c.JSON(200, data)
}

func (h *RoleHandler) Update(c *gin.Context) {

	id, _ := strconv.Atoi(c.Param("id"))

	var req struct {
		Description string `json:"description"`
		Level       int    `json:"level"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	userIDVal, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized!"})
		c.Abort()
		return
	}

	actorID := userIDVal.(uint)

	err := h.service.Update(
		actorID,
		uint(id),
		req.Description,
		req.Level,
	)

	if err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	c.JSON(200, gin.H{"message": "role updated"})
}

func (h *RoleHandler) Delete(c *gin.Context) {

	id, _ := strconv.Atoi(c.Param("id"))

	userIDVal, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized!"})
		c.Abort()
		return
	}

	actorID := userIDVal.(uint)

	err := h.service.Delete(actorID, uint(id))
	if err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	c.JSON(200, gin.H{"message": "role deleted"})
}
