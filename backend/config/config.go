package config

import (
	"os"
	"strconv"
)

type Config struct {
	Port          string
	JWTSecret     string
	EncryptionKey string
	AdminUser     string
	AdminPassword string
	ReadOnly      bool
	DataDir       string
}

func Load() *Config {
	return &Config{
		Port:          getEnv("PORT", "3000"),
		JWTSecret:     getEnv("JWT_SECRET", ""),
		EncryptionKey: getEnv("ENCRYPTION_KEY", ""),
		AdminUser:     getEnv("ADMIN_USER", "admin"),
		AdminPassword: getEnv("ADMIN_PASSWORD", ""),
		ReadOnly:      getEnvBool("READ_ONLY", false),
		DataDir:       getEnv("DATA_DIR", "./data"),
	}
}

func (c *Config) Validate() error {
	if c.JWTSecret == "" {
		return &ConfigError{Field: "JWT_SECRET", Message: "JWT_SECRET is required"}
	}
	if len(c.JWTSecret) < 32 {
		return &ConfigError{Field: "JWT_SECRET", Message: "JWT_SECRET must be at least 32 characters"}
	}
	if c.EncryptionKey == "" {
		return &ConfigError{Field: "ENCRYPTION_KEY", Message: "ENCRYPTION_KEY is required"}
	}
	if len(c.EncryptionKey) != 32 {
		return &ConfigError{Field: "ENCRYPTION_KEY", Message: "ENCRYPTION_KEY must be exactly 32 bytes"}
	}
	if c.AdminPassword == "" {
		return &ConfigError{Field: "ADMIN_PASSWORD", Message: "ADMIN_PASSWORD is required"}
	}
	return nil
}

type ConfigError struct {
	Field   string
	Message string
}

func (e *ConfigError) Error() string {
	return e.Message
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvBool(key string, defaultValue bool) bool {
	if value := os.Getenv(key); value != "" {
		if b, err := strconv.ParseBool(value); err == nil {
			return b
		}
	}
	return defaultValue
}
