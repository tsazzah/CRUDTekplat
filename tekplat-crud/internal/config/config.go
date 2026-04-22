package config

import (
	"fmt"
	"os"
	"github.com/joho/godotenv"
)

type Config struct {
	AppAddr    string
	DBHost     string
	DBPort     string
	DBName     string
	DBUser     string
	DBPassword string
}

func Load() Config {
	// This looks for the .env file
	_ = godotenv.Load() 

	return Config{
		AppAddr:    getEnv("APP_ADDR", ":1122"),
		DBHost:     getEnv("DB_HOST", "127.0.0.1"),
		DBPort:     getEnv("DB_PORT", "3306"),
		DBName:     getEnv("DB_NAME", "crud_db"),
		DBUser:     getEnv("DB_USER", "crud_user"),
		DBPassword: getEnv("DB_PASSWORD", "123456"),
	}
}

// Ensure this function is outside the Load() function
func getEnv(key, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}

func (c Config) DatabaseDSN() string {
	return fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?parseTime=true&charset=utf8mb4&loc=Local",
		c.DBUser,
		c.DBPassword,
		c.DBHost,
		c.DBPort,
		c.DBName,
	)
}
