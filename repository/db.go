package repository

import (
	"log"

	"profile-service-go/config" // <--- CORREGIDO
	"profile-service-go/model"  // <--- CORREGIDO

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func InitDB() {
	var err error
	dbURL := config.GetDBConfig()

	DB, err = gorm.Open(postgres.Open(dbURL), &gorm.Config{})
	if err != nil {
		log.Fatal("Falló la conexión a la base de datos: ", err)
	}

	// Migrar el esquema (crear la tabla 'perfiles' si no existe)
	err = DB.AutoMigrate(&model.Perfil{})
	if err != nil {
		log.Fatal("Falló la migración de la base de datos: ", err)
	}

	log.Println("✅ Base de datos conectada y migrada")
}
