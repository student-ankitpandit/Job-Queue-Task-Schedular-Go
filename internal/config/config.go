package config

import (
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	DatabaseURL string 
}

func LoadConfig() Config {
	godotenv.Load()


	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		panic("DATABASE_URL environment variable is not set")
	}

	return Config{
		DatabaseURL: databaseURL,
	}
}