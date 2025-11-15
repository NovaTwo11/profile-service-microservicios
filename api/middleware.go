package api

import (
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"net/http"
)

// AuthMiddleware extrae el ID de usuario del header (enviado por el Gateway)
// y lo inyecta en el contexto de Gin.
func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		userIDStr := c.GetHeader("X-User-ID")
		if userIDStr == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Header X-User-ID faltante (configuración del Gateway?)"})
			c.Abort()
			return
		}

		userID, err := uuid.Parse(userIDStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Header X-User-ID inválido"})
			c.Abort()
			return
		}

		// Inyectar el ID en el contexto para los handlers
		c.Set("userID", userID)
		c.Next()
	}
}
