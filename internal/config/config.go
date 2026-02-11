package config

import (
	"log"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	Port              string
	AuthServiceURL    string
	UserServiceURL    string
	ProductServiceURL string
	AllowedOrigins      string
	AuthRateLimit       int
	ProxyTimeout        int
	RateLimitExpiration int
}

func LoadConfig() *Config {
	if err := godotenv.Load(); err != nil {
		// Try loading from parent directory (useful when running from cmd/)
		if err := godotenv.Load("../.env"); err != nil {
			log.Println("No .env file found, using default/env variables")
		}
	}

	return &Config{
		Port:                getEnv("PORT", ""),
		AuthServiceURL:      getEnv("AUTH_SERVICE_URL", ""),
		UserServiceURL:      getEnv("USER_SERVICE_URL", ""),
		ProductServiceURL:   getEnv("PRODUCT_SERVICE_URL", ""),
		AllowedOrigins:      getEnv("ALLOWED_ORIGINS", "*"),
		AuthRateLimit:       getEnvAsInt("AUTH_RATE_LIMIT", 20),
		ProxyTimeout:        getEnvAsInt("PROXY_TIMEOUT", 5000),             // ms
		RateLimitExpiration: getEnvAsInt("RATE_LIMIT_EXPIRATION", 60),       // seconds
	}
}

func getEnv(key, fallback string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return fallback
}

func getEnvAsInt(key string, fallback int) int {
	valueStr := getEnv(key, "")
	if value, err := strconv.Atoi(valueStr); err == nil {
		return value
	}
	return fallback
}
