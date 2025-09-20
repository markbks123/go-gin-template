package config

import (
	"log"
	models "myginapp/models/config"
	"os"

	"github.com/joho/godotenv"
)

var AppConfig *models.Config

func LoadConfig() {
	if err := godotenv.Load(); err != nil {
		log.Println(".env file not found, using system environment variables")
	}

	AppConfig = &models.Config{

		DBUser:     os.Getenv("DB_USER"),
		DBPass:     os.Getenv("DB_PASS"),
		DBHost:     os.Getenv("DB_HOST"),
		DBPort:     os.Getenv("DB_PORT"),
		DBName:     os.Getenv("DB_NAME"),
		ServerPort: os.Getenv("SERVER_PORT"),
		JWTSecret:  os.Getenv("JWT_SECRET"),
	}

	if AppConfig.ServerPort == "" {
		AppConfig.ServerPort = "8080"
	}
}
