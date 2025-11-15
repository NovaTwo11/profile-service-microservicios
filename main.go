package main

import (
	"log"
	"os"

	"profile-service-go/api"        // <--- CORREGIDO
	"profile-service-go/repository" // <--- CORREGIDO

	"github.com/gin-gonic/gin"
)

func main() {
	// 1. Conectar a la Base de Datos
	repository.InitDB()

	// 2. Configurar servidor Gin
	router := gin.Default()

	// Endpoint de Health (público)
	router.GET("/health", api.HealthCheck)

	// Agrupar rutas de la API
	apiRoutes := router.Group("/api")
	{
		// Rutas para el API Gateway (Agregación)
		// Esta ruta NO usa el middleware porque el Gateway ya validó el token.
		apiRoutes.GET("/perfiles/por-usuario/:userId", api.GetPerfilPorUsuarioID)

		// Rutas para el usuario final (requieren X-User-ID)
		profileGroup := apiRoutes.Group("/perfiles")
		profileGroup.Use(api.AuthMiddleware()) // <--- Aplica el middleware
		{
			profileGroup.GET("", api.GetMiPerfil)    // Obtiene el perfil propio
			profileGroup.PUT("", api.UpdateMiPerfil) // Actualiza el perfil propio
		}
	}

	// Puerto (default 8081)
	port := os.Getenv("PORT")
	if port == "" {
		port = "8081"
	}

	log.Printf("🚀 Profile Service (Go) escuchando en el puerto %s", port)
	router.Run(":" + port)
}
