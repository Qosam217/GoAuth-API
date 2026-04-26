package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type UserHandler struct{}

func NewUserHandler() *UserHandler {
	return &UserHandler{}
}

// for login endpoint
func (h *UserHandler) Profile(c *gin.Context) {
	username, _ := c.Get("username")
	email, _ := c.Get("email")
	role, _ := c.Get("role")

	c.JSON(http.StatusOK, gin.H{
		"username": username,
		"email":    email,
		"role":     role,
	})
}
