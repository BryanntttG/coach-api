package middleware

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/BryanntttG/coach-app-api/internal/utils"
	"github.com/gin-gonic/gin"
)

func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {

		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "missing Authorization header"})
			c.Abort()
			return
		}

		// Expected format: Bearer <token>
		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid Authorization header"})
			c.Abort()
			return
		}

		token := parts[1]

		coachID, err := utils.ValidateToken(token)

		fmt.Println("DEBUG TOKEN coach_id =", coachID, "err=", err)

		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid token"})
			c.Abort()
			return
		}

		// THIS IS THE IMPORTANT PART
		c.Set("coach_id", int(coachID))

		c.Next()
	}
}
