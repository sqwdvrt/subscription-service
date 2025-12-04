package config

import (
	"github.com/joho/godotenv"
	"log"
	"os"
)

type Config struct {
	DBHost   string
	DBPort   string
	DBUser   string
	DBPAss   string
	DBName   string
	HTTPPort string
}

func Load() *Config {
	err := godotenv.Load()
	if err != nil {
		log.Println("warning: .env not found, using system env")
	}

	return &Config{
		DBHost:   os.Getenv("DB_HOST"),
		DBPort:   os.Getenv("DB_PORT"),
		DBUser:   os.Getenv("DB_USER"),
		DBPAss:   os.Getenv("DB_PASS"),
		DBName:   os.Getenv("DB_NAME"),
		HTTPPort: os.Getenv("HTTP_PORT"),
	}
}
