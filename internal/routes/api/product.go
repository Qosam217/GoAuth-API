package api

import (
	"goAuth/internal/bootstrap"
	"goAuth/internal/delivery/http/middleware"

	"github.com/gin-gonic/gin"
)

func RegisterProductRoutes(r *gin.RouterGroup, c *bootstrap.Container) {
	product := r.Group("/products")
	{
		product.POST("",
			middleware.Authorize(c.PermissionCache, "product", "create"),
			c.ProductHandler.Create,
		)

		product.GET("",
			middleware.Authorize(c.PermissionCache, "product", "view"),
			c.ProductHandler.GetAll,
		)

		product.GET("/:id",
			middleware.Authorize(c.PermissionCache, "product", "view"),
			c.ProductHandler.GetByID,
		)

		product.PUT("/:id",
			middleware.Authorize(c.PermissionCache, "product", "update"),
			c.ProductHandler.Update,
		)

		product.DELETE("/:id",
			middleware.Authorize(c.PermissionCache, "product", "delete"),
			c.ProductHandler.Delete,
		)
	}
}
