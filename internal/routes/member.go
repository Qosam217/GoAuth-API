package routes

import (
	"goAuth/internal/bootstrap"
	"goAuth/internal/delivery/http/middleware"

	"github.com/gin-gonic/gin"
)

func registerMemberRoutes(r *gin.Engine, c *bootstrap.Container) {
	member := r.Group("/member")
	member.Use(middleware.Authenticate())

	member.GET("/profile", c.UserHandler.Profile)
	member.POST("/logout", c.AuthHandler.Logout)
}
