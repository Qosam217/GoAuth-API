package routes

import (
	"goAuth/internal/bootstrap"

	"github.com/gin-gonic/gin"
)

func registerAuthRoutes(r *gin.Engine, c *bootstrap.Container) {
	auth := r.Group("/auth")

	auth.POST("/login", c.AuthHandler.Login)
	auth.POST("/register", c.AuthHandler.Register)
	auth.POST("/refresh", c.AuthHandler.Refresh)
}
