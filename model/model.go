package model

import (
	"github.com/google/uuid"
	"gorm.io/datatypes"
)

// Perfil coincide con los requisitos del PDF
type Perfil struct {
	UsuarioID          uuid.UUID      `gorm:"type:uuid;primary_key" json:"userId"`
	Apodo              string         `json:"apodo"`
	Biografia          string         `json:"biografia"`
	PaginaPersonal     string         `json:"paginaPersonal"`
	Direccion          string         `json:"direccion"`
	Organizacion       string         `json:"organizacion"`
	PaisResidencia     string         `json:"paisResidencia"`
	InformacionPublica bool           `json:"informacionPublica"`
	RedesSociales      datatypes.JSON `json:"redesSociales"`
}

// UpdatePerfilRequest se usa para el PUT/POST
// Es idéntico a Perfil, pero GORM no se queja de la Primary Key
type UpdatePerfilRequest struct {
	Apodo              string                 `json:"apodo"`
	Biografia          string                 `json:"biografia"`
	PaginaPersonal     string                 `json:"paginaPersonal"`
	Direccion          string                 `json:"direccion"`
	Organizacion       string                 `json:"organizacion"`
	PaisResidencia     string                 `json:"paisResidencia"`
	InformacionPublica bool                   `json:"informacionPublica"`
	RedesSociales      map[string]interface{} `json:"redesSociales"`
}
