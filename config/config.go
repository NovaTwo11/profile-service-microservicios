package config

import (
	"os"
)

func GetDBConfig() string {
	// Leemos la variable de entorno, con un valor por defecto
	// para desarrollo local (si no está en Docker)
	dbURL := os.Getenv("DB_URL")
	if dbURL == "" {
		dbURL = "postgresql://admin:admin123@localhost:5432/tallerdb"
	}
	return dbURL
}
