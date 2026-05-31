// config/config.go
package config

import (
	"os"
	"strconv"
	"time"
)

type Config struct {
	DatabaseURL        string
	ServerPort         string
	XenditAPIKey       string
	XenditWebhookToken string
	PaymentExpiration  time.Duration
	FrontendURL        string
	JWTSecret          string
	SMTP               *SMTPConfig
}

type SMTPConfig struct {
	Host     string
	Port     int
	Username string
	Password string
	From     string
}

func LoadConfig() (*Config, error) {
	portStr := getEnv("SMTP_PORT", "587")

	val, err := strconv.Atoi(portStr)
	if err != nil {
		return nil, err
	}

	smtp := SMTPConfig{
		Host:     getEnv("SMTP_HOST", "smtp.gmail.com"),
		Port:     val,
		Username: getEnv("SMTP_USERNAME", ""),
		Password: getEnv("SMTP_PASSWORD", ""),
		From:     getEnv("EMAIL_FROM", "noreply@localhost.com"),
	}
	conf := Config{
		DatabaseURL:        getEnv("DATABASE_URL", "postgres://postgres:Password-01@localhost:5433/sarva?sslmode=disable"),
		ServerPort:         getEnv("SERVER_PORT", "8080"),
		XenditAPIKey:       getEnv("XENDIT_API_KEY", ""),
		XenditWebhookToken: getEnv("XENDIT_WEBHOOK_TOKEN", ""),
		SMTP:               &smtp,
		PaymentExpiration:  30 * time.Minute,
		FrontendURL:        getEnv("FRONTEND_URL", "http://localhost:3000"),
		JWTSecret:          getEnv("JWT_SECRET", "your-secret-key-change-this-in-production"),
	}

	return &conf, nil
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
