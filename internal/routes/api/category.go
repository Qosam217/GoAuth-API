package api

import (
	"goAuth/internal/bootstrap"
	"goAuth/internal/delivery/http/middleware"

	"github.com/gin-gonic/gin"
)

func RegisterCategoryRoutes(r *gin.RouterGroup, c *bootstrap.Container) {
	category := r.Group("/category")
	{
		category.POST("",
			middleware.Authorize(c.PermissionCache, "category", "create"),
			c.CategoryHandler.Create,
		)

		category.GET("",
			middleware.Authorize(c.PermissionCache, "category", "view"),
			c.CategoryHandler.GetAll,
		)

		category.GET("/:id",
			middleware.Authorize(c.PermissionCache, "category", "view"),
			c.CategoryHandler.GetById,
		)

		category.PUT("/:id",
			middleware.Authorize(c.PermissionCache, "category", "update"),
			c.CategoryHandler.Update,
		)

		category.DELETE("/:id",
			middleware.Authorize(c.PermissionCache, "category", "delete"),
			c.CategoryHandler.Delete,
		)
	}
}
