package config

import (
	"os"
)

// Config holds all configuration values for transaction-service.
type Config struct {
	ServiceName string
	HTTPPort    string

	DBHost     string
	DBPort     string
	DBUser     string
	DBPassword string
	DBName     string
	DBSSLMode  string

	RedisHost     string
	RedisPort     string
	RedisPassword string

	RabbitMQURL string
}

// Load reads config from environment variables with sensible defaults.
func Load() *Config {
	return &Config{
		ServiceName: getEnv("SERVICE_NAME", "transaction-service"),
		HTTPPort:    getEnv("HTTP_PORT", "8088"),

		DBHost:     getEnv("DB_HOST", "localhost"),
		DBPort:     getEnv("DB_PORT", "5432"),
		DBUser:     getEnv("DB_USER", "economy"),
		DBPassword: getEnv("DB_PASSWORD", "economy_pass"),
		DBName:     getEnv("DB_NAME", "transaction_db"),
		DBSSLMode:  getEnv("DB_SSLMODE", "disable"),

		RedisHost:     getEnv("REDIS_HOST", "localhost"),
		RedisPort:     getEnv("REDIS_PORT", "6379"),
		RedisPassword: getEnv("REDIS_PASSWORD", ""),

		RabbitMQURL: getEnv("RABBITMQ_URL", "amqp://guest:guest@localhost:5672/"),
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
