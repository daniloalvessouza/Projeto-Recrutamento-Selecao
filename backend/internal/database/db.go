package database

import (
	"fmt"
	"log"

	"recrutamento-backend/internal/config"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func Connect(env config.Env) *gorm.DB {
	dsn := fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%s sslmode=disable TimeZone=America/Sao_Paulo",
		env.DBHost,
		env.DBUser,
		env.DBPassword,
		env.DBName,
		env.DBPort,
	)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("erro ao conectar no banco: %v", err)
	}

	if err := RunMigrations(db); err != nil {
		log.Fatalf("erro ao migrar banco: %v", err)
	}

	return db
}
