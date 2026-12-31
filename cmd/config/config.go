package config

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

const PORT = "PORT"

type Config struct {
	Port string
}

func LoadEnv() (Config, error) {
	err := godotenv.Load()
	if err != nil {
		return Config{}, fmt.Errorf("couldn't load .env file: %v", err)
	}

	port := os.Getenv(PORT)
	if port == "" {
		port = "8080"
	}

	return Config{
		Port: port,
	}, nil
}
