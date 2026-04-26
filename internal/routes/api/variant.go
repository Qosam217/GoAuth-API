package api

import (
	"goAuth/internal/bootstrap"
	"goAuth/internal/delivery/http/middleware"

	"github.com/gin-gonic/gin"
)

func RegisterVariantRoutes(r *gin.RouterGroup, c *bootstrap.Container) {
	variant := r.Group("/variants")
	{
		variant.POST("",
			middleware.Authorize(c.PermissionCache, "variant", "create"),
			c.VariantHandler.Create,
		)

		variant.GET("",
			middleware.Authorize(c.PermissionCache, "variant", "view"),
			c.VariantHandler.GetAll,
		)

		variant.GET("/:id",
			middleware.Authorize(c.PermissionCache, "variant", "view"),
			c.VariantHandler.GetByID,
		)

		variant.PUT("/:id",
			middleware.Authorize(c.PermissionCache, "variant", "update"),
			c.VariantHandler.Update,
		)

		variant.PUT("/:id/stock",
			middleware.Authorize(c.PermissionCache, "variant", "update"),
			c.VariantHandler.UpdateStock,
		)

		variant.DELETE("/:id",
			middleware.Authorize(c.PermissionCache, "variant", "delete"),
			c.VariantHandler.Delete,
		)
	}
}
