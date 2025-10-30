package database

import (
	"log"

	"github.com/marcelgrundig/Food/models"
	"github.com/marcelgrundig/Food/shared"
)

func MigrateUp() error {
	db, err := shared.NewPostgres()
	if err != nil {
		panic(err)
	}

	// Support for UUID
	err = db.Exec(`CREATE EXTENSION IF NOT EXISTS "uuid-ossp";`).Error
	if err != nil {
		panic(err)
	}

	// Migrate DB
	err = db.AutoMigrate(&models.UserModel{}, &models.AppTokenModel{})
	if err != nil {
		panic(err)
	}

	log.Println("MIGRATION SUCCESSFUL")
	return nil
}
