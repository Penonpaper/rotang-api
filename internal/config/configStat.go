package config

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

func init() {
	if err := godotenv.Load(); err != nil {
		fmt.Println("No .env file | FILE ERROR")
	}
}

type Config struct {
	DBHost     string
	DBPort     string
	DBUser     string
	DBPassword string
	DBName     string
	JWTSecret  string
}

func InitializeConfig() *Config {
	return &Config{
		DBHost:     getEnv("DB_Host"),
		DBPort:     getEnv("DB_Port"),
		DBUser:     getEnv("DB_User"),
		DBPassword: getEnv("DB_Password"),
		DBName:     getEnv("DB_Name"),
		JWTSecret:  getEnv("JWTSecret"),
	}
}

func getEnv(key string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return ""
}

func GetJWT(key string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return ""
}
