package api

import (
	"encoding/json"
	"net/http"

	"profile-service-go/model"      // <--- CORREGIDO
	"profile-service-go/repository" // <--- CORREGIDO

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/datatypes"
)

// HealthCheck (Requerido por)
func HealthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":  "UP",
		"service": "profile-service-go",
	})
}

// GetPerfilPorUsuarioID (Usado por el ApiGateway para la agregación)
func GetPerfilPorUsuarioID(c *gin.Context) {
	userIDStr := c.Param("userId")
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID de usuario inválido"})
		return
	}

	var perfil model.Perfil
	// Buscar el perfil por el ID de usuario
	result := repository.DB.First(&perfil, "usuario_id = ?", userID)

	if result.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Perfil no encontrado"})
		return
	}

	c.JSON(http.StatusOK, perfil)
}

// GetMiPerfil (Usado por el usuario autenticado para ver su propio perfil)
func GetMiPerfil(c *gin.Context) {
	// Extraemos el userID que el AuthMiddleware inyectó
	userID := c.MustGet("userID").(uuid.UUID)

	var perfil model.Perfil
	// Buscar. Si no existe, creamos uno vacío en la BD.
	result := repository.DB.FirstOrCreate(&perfil, model.Perfil{UsuarioID: userID})

	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "No se pudo obtener o crear el perfil"})
		return
	}

	c.JSON(http.StatusOK, perfil)
}

// UpdateMiPerfil (Usado por el usuario autenticado para actualizar su perfil)
func UpdateMiPerfil(c *gin.Context) {
	userID := c.MustGet("userID").(uuid.UUID)

	var req model.UpdatePerfilRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Convertir el map de redes sociales a JSONB
	redesJSON, err := json.Marshal(req.RedesSociales)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error procesando redes sociales"})
		return
	}

	// 1. Encontrar el perfil existente o crear uno nuevo si no existe
	var perfil model.Perfil
	repository.DB.FirstOrCreate(&perfil, model.Perfil{UsuarioID: userID})

	// 2. Actualizar los campos
	perfil.Apodo = req.Apodo
	perfil.Biografia = req.Biografia
	perfil.PaginaPersonal = req.PaginaPersonal
	perfil.Direccion = req.Direccion
	perfil.Organizacion = req.Organizacion
	perfil.PaisResidencia = req.PaisResidencia
	perfil.InformacionPublica = req.InformacionPublica
	perfil.RedesSociales = datatypes.JSON(redesJSON)

	// 3. Guardar en la BD
	result := repository.DB.Save(&perfil)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "No se pudo actualizar el perfil"})
		return
	}

	c.JSON(http.StatusOK, perfil)
}
