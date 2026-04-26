package routes

import (
	"goAuth/internal/bootstrap"
	"goAuth/internal/delivery/http/middleware"
	apiRoute "goAuth/internal/routes/api"

	"github.com/gin-gonic/gin"
)

func registerApiRoutes(r *gin.Engine, c *bootstrap.Container) {
	api := r.Group("/api")
	api.Use(middleware.Authenticate())

	apiRoute.RegisterCategoryRoutes(api, c)
	apiRoute.RegisterProductRoutes(api, c)
	apiRoute.RegisterOrderRoutes(api, c)
	apiRoute.RegisterVariantRoutes(api, c)
	apiRoute.RegisterPermissionRoutes(api, c)
}
