package config

import (
	"os"
	"strconv"

	"github.com/joho/godotenv"

	"github.com/HardDie/foursouls_server/internal/db"
	"github.com/HardDie/foursouls_server/internal/logger"
)

type Config struct {
	DB   db.DBConfig
	Port string
}

func Get() *Config {
	if err := godotenv.Load(); err != nil {
		if check := os.IsNotExist(err); !check {
			logger.Error.Printf("failed to load env vars: %s", err)
		}
	}

	return &Config{
		DB: db.DBConfig{
			Host:     getEnv("DB_HOST", "db"),
			Port:     getEnvAsInt("DB_PORT", 5432),
			User:     getEnv("DB_USER", "foursouls_server"),
			Password: getEnv("DB_PWD", "foursouls_server"),
			Database: getEnv("DB_DB", "db"),
		},
		Port: getEnv("PORT", ":8080"),
	}
}

func getEnv(key string, defaultValue string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return defaultValue
}
func getEnvAsInt(key string, defaultValue int) int {
	value := getEnv(key, "")
	if v, e := strconv.Atoi(value); e == nil {
		return v
	}
	return defaultValue
}
