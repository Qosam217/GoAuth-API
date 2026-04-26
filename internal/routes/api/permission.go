package api

import (
	"goAuth/internal/bootstrap"
	"goAuth/internal/delivery/http/middleware"

	"github.com/gin-gonic/gin"
)

func RegisterPermissionRoutes(r *gin.RouterGroup, c *bootstrap.Container) {
	permission := r.Group("/permission")

	permission.POST("",
		middleware.Authorize(c.PermissionCache, "permission", "create"),
		c.PermissionHandler.Create,
	)

	permission.GET("",
		middleware.Authorize(c.PermissionCache, "permission", "view"),
		c.PermissionHandler.GetAll,
	)

	permission.GET("/:id",
		middleware.Authorize(c.PermissionCache, "permission", "view"),
		c.PermissionHandler.GetByID,
	)

	permission.PUT("/:id",
		middleware.Authorize(c.PermissionCache, "permission", "update"),
		c.PermissionHandler.Update,
	)

	permission.DELETE("/:id",
		middleware.Authorize(c.PermissionCache, "permission", "delete"),
		c.PermissionHandler.Delete,
	)
}
