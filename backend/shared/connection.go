package shared

import (
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func NewPostgres() (*gorm.DB, error) {

	var dbHost string
	var dbPort string
	var dbUser string
	var dbPassword string
	var dbName string
	var sslMode string

	if os.Getenv("APP_MODE") == "PROD" {
		dbHost = os.Getenv("PROD_DB_HOST")
		dbPort = os.Getenv("PROD_DB_PORT")
		dbUser = os.Getenv("PROD_DB_USER")
		dbPassword = os.Getenv("PROD_DB_PASSWORD")
		dbName = os.Getenv("PROD_DB_NAME")
		sslMode = os.Getenv("PROD_SSL_MODE")
	} else {
		err := godotenv.Load()
		if err != nil {
			log.Fatal("Error loading .env file")
		}
		dbHost = os.Getenv("DEV_DB_HOST")
		dbPort = os.Getenv("DEV_DB_PORT")
		dbUser = os.Getenv("DEV_DB_USER")
		dbPassword = os.Getenv("DEV_DB_PASSWORD")
		dbName = os.Getenv("DEV_DB_NAME")
		sslMode = os.Getenv("DEV_SSL_MODE")
	}

	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=%s", dbHost, dbUser, dbPassword, dbName, dbPort, sslMode)
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{TranslateError: true})
	if err != nil {
		return nil, err
	}
	log.Default().Println("DB Connection successfull")
	return db, nil
}
