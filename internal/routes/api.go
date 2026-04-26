package routes

import (
	"goAuth/internal/bootstrap"
	"goAuth/internal/delivery/http/middleware"

	"github.com/gin-gonic/gin"
)

func registerApiRoutes(r *gin.Engine, c *bootstrap.Container) {
	api := r.Group("/api")
	api.Use(middleware.Authenticate())

	registerCategoryRoutes(r, c)
	registerProductRoutes(r, c)
	registerOrderRoutes(r, c)
	registerVariantRoutes(r, c)
}
