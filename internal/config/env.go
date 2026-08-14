package config

import (
	"fmt"
	"os"
	"strconv"

	"github.com/go-playground/validator/v10"
	"github.com/joho/godotenv"
)

type Config struct {
	IsProd        bool
	MongoURI      string `validate:"required,url"`
	MongoDatabase string `validate:"required"`
	JWTSecret     string `validate:"required,min=8"`
	Port          int    `validate:"required"`
}

func Load() (*Config, error) {
	_ = godotenv.Load()

	IsProd, err := strconv.ParseBool(getEnv("IS_PROD", "false"))
	if err != nil {
		return nil, fmt.Errorf("invalid IsProd value: %w", err)
	}

	port, err := strconv.Atoi(getEnv("PORT", "3000"))
	if err != nil {
		return nil, fmt.Errorf("invalid Port value: %w", err)
	}

	cfg := &Config{
		IsProd:        IsProd,
		MongoURI:      os.Getenv("MONGO_URI"),
		MongoDatabase: os.Getenv("MONGO_DATABASE"),
		JWTSecret:     os.Getenv("JWT_SECRET"),
		Port:          port,	
	}

	if err := validator.New().Struct(cfg); err != nil {
		return nil, fmt.Errorf("invalid configuration: %w", err)
	}

	return cfg, nil
}

func getEnv(key, fallback string) string {
	value := os.Getenv(key)

	if value == "" {
		return fallback
	}

	return value
}
