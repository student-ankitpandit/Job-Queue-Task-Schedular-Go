package config

import (
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	DatabaseURL string
	Port      string
	Env       string
}

func LoadConfig() Config {
	godotenv.Load()

	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		panic("DATABASE_URL environment variable is not set")
	}
	
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080" 
	}

	env := os.Getenv("ENV")
	if env == "" {
		env = "development"
	}

	return Config{
		DatabaseURL: databaseURL,
		Port:      port,
		Env:       env,
	}
}