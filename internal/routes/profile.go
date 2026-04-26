package routes

import (
	"goAuth/internal/bootstrap"
	"goAuth/internal/delivery/http/middleware"

	"github.com/gin-gonic/gin"
)

func registerProfileRoutes(r *gin.Engine, c *bootstrap.Container) {
	profile := r.Group("/profile")
	profile.Use(middleware.Authenticate())

	profile.GET("", c.UserHandler.Profile)
	profile.POST("/logout", c.AuthHandler.Logout)
}
