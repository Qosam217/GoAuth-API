package main

import (
	"fmt"
	"goAuth/internal/bootstrap"
	"goAuth/internal/config"
	"goAuth/internal/infrastructure/cache"
	"goAuth/internal/infrastructure/database"
	"goAuth/internal/routes"
	"time"

	"github.com/gin-gonic/gin"
)

func main() {
	// Load environment variables
	config.LoadEnv()

	// Connect to the database and run migrations
	database.ConnectDB()
	database.Migrate()

	// Create permission cache and load container
	permCache := cache.NewPermissionCache()
	c := bootstrap.NewContainer(permCache)

	// Refresh permission cache every 5 minutes
	c.AuthService.LoadPermissionCache(permCache)
	go func() {
		ticker := time.NewTicker(5 * time.Minute)

		for range ticker.C {
			c.AuthService.LoadPermissionCache(permCache)
		}
	}()

	// Initialize Gin router and register routes
	r := gin.Default()
	routes.RegisterRoutes(r, c)

	// Start the server
	fmt.Println("Server running on port 8080")
	r.Run(":8080")
}
