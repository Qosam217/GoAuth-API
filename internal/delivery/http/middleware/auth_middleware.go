package middleware

import (
	"fmt"
	"net/http"
	"os"
	"strings"

	"goAuth/internal/infrastructure/cache"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

func Authenticate() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")

		// check existing auth header
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "missing token!"})
			c.Abort()
			return
		}

		// using bearer token with format: Bearer <token>
		tokenString := strings.Split(authHeader, " ")
		if len(tokenString) != 2 {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid token format!"})
			c.Abort()
			return
		}

		// validate jwt token
		token, err := jwt.Parse(tokenString[1], func(t *jwt.Token) (any, error) {

			if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fmt.Errorf("unexpected signing method")
			}

			return []byte(os.Getenv("JWT_SECRET")), nil
		})
		if err != nil || !token.Valid {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid token!"})
			c.Abort()
			return
		}

		// check claims in jwt token
		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid token claims!"})
			c.Abort()
			return
		}

		// inject to context
		c.Set("user_id", claims["user_id"])
		c.Set("username", claims["username"])
		c.Set("email", claims["email"])

		c.Next()
	}
}

func Authorize(permCache *cache.PermissionCache, resource, action string) gin.HandlerFunc {
	return func(c *gin.Context) {
		userIDVal, exists := c.Get("user_id")
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized!"})
			c.Abort()
			return
		}

		userID := uint(userIDVal.(float64))
		key := resource + ":" + action

		if !permCache.Has(userID, key) {
			c.JSON(403, gin.H{"error": "forbidden"})
			c.Abort()
			return
		}

		c.Next()
	}
}
