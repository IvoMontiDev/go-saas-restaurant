package config

import (
	"os"
	"strconv"
)

type Config struct {
	Server   ServerConfig
	Database DatabaseConfig
}

type ServerConfig struct {
	Port int
}

type DatabaseConfig struct {
	AdminHost     string
	AdminPort     int
	AdminUser     string
	AdminPassword string
	AdminDBName   string

	TenantHost     string
	TenantPort     int
	TenantUser     string
	TenantPassword string
}

func Load() (*Config, error) {
	return &Config{
		Server: ServerConfig{
			Port: getEnvInt("PORT", 8080),
		},
		Database: DatabaseConfig{
			AdminHost:     getEnv("ADMIN_DB_HOST", "localhost"),
			AdminPort:     getEnvInt("ADMIN_DB_PORT", 3306),
			AdminUser:     getEnv("ADMIN_DB_USER", "root"),
			AdminPassword: getEnv("ADMIN_DB_PASSWORD", ""),
			AdminDBName:   getEnv("ADMIN_DB_NAME", "restaurant_admin"),

			TenantHost:     getEnv("TENANT_DB_HOST", "localhost"),
			TenantPort:     getEnvInt("TENANT_DB_PORT", 3306),
			TenantUser:     getEnv("TENANT_DB_USER", "tenant_user"),
			TenantPassword: getEnv("TENANT_DB_PASSWORD", ""),
		},
	}, nil
}

func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	n, err := strconv.Atoi(value)
	if err != nil {
		return fallback
	}
	return n
}
