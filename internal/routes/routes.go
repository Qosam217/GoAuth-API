package routes

import (
	"goAuth/internal/bootstrap"
	"time"

	"github.com/gin-gonic/gin"
)

var startedAt = time.Now()

func RegisterRoutes(r *gin.Engine, c *bootstrap.Container) {
	// using /auth as prefix for auth routes
	// route that not require authentication should be registered here
	registerAuthRoutes(r, c)

	// using /profile as prefix for member routes
	// route that require authentication should be registered here
	registerProfileRoutes(r, c)

	// using /api as prefix for api routes
	// route that require authentication and authorization should be registered here
	registerApiRoutes(r, c)

	// route to check if the server is running and get some basic info about the server
	r.GET("/ping", func(ctx *gin.Context) {
		ctx.JSON(200, gin.H{
			"status":     "ok",
			"started_at": startedAt.Format(time.RFC3339),
			"uptime":     time.Since(startedAt).String(),
			"now":        time.Now().Format(time.RFC3339),
		})
	})
}
