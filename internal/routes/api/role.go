package api

import (
	"goAuth/internal/bootstrap"
	"goAuth/internal/delivery/http/middleware"

	"github.com/gin-gonic/gin"
)

func RegisterRoleRoutes(r *gin.RouterGroup, c *bootstrap.Container) {

	role := r.Group("/role")

	role.POST("",
		middleware.Authorize(c.PermissionCache, "role", "create"),
		c.RoleHandler.Create,
	)

	role.GET("",
		middleware.Authorize(c.PermissionCache, "role", "view"),
		c.RoleHandler.GetAll,
	)

	role.GET("/:id",
		middleware.Authorize(c.PermissionCache, "role", "view"),
		c.RoleHandler.GetByID,
	)

	role.PUT("/:id",
		middleware.Authorize(c.PermissionCache, "role", "update"),
		c.RoleHandler.Update,
	)

	role.DELETE("/:id",
		middleware.Authorize(c.PermissionCache, "role", "delete"),
		c.RoleHandler.Delete,
	)
}
