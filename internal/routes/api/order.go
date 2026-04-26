package api

import (
	"goAuth/internal/bootstrap"
	"goAuth/internal/delivery/http/middleware"

	"github.com/gin-gonic/gin"
)

func RegisterOrderRoutes(r *gin.RouterGroup, c *bootstrap.Container) {
	orders := r.Group("/orders")
	{
		orders.POST("",
			middleware.Authorize(c.PermissionCache, "order", "create"),
			c.OrderHandler.Create,
		)

		orders.GET("",
			middleware.Authorize(c.PermissionCache, "order", "view"),
			c.OrderHandler.GetMyOrders,
		)

		orders.GET("/:id",
			middleware.Authorize(c.PermissionCache, "order", "view"),
			c.OrderHandler.GetByID,
		)

		orders.PUT("/:id/status",
			middleware.Authorize(c.PermissionCache, "order", "update"),
			c.OrderHandler.UpdateStatus,
		)

		orders.DELETE("/:id",
			middleware.Authorize(c.PermissionCache, "order", "delete"),
			c.OrderHandler.Cancel,
		)
	}
}
