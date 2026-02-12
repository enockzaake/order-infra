package config

import (
	"os"
	"strconv"
	"strings"
)

// Config holds application configuration from environment variables.
type Config struct {
	Port         int
	LogLevel     string
	Env          string
	DatabaseURL  string
	RabbitMQURL  string
	KafkaBrokers []string
}

// Load reads config from environment with defaults.
func Load() *Config {
	port := 8080
	if p := os.Getenv("PORT"); p != "" {
		if v, err := strconv.Atoi(p); err == nil {
			port = v
		}
	}
	logLevel := "info"
	if l := os.Getenv("LOG_LEVEL"); l != "" {
		logLevel = l
	}
	env := "development"
	if e := os.Getenv("ENV"); e != "" {
		env = e
	}
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgres://postgres:postgres@localhost:5432/orders?sslmode=disable"
	}
	rabbitURL := os.Getenv("RABBITMQ_URL")
	if rabbitURL == "" {
		rabbitURL = "amqp://guest:guest@localhost:5672/"
	}
	kafkaBrokers := []string{"localhost:9092"}
	if b := os.Getenv("KAFKA_BROKERS"); b == "disabled" {
		kafkaBrokers = nil
	} else if b != "" {
		kafkaBrokers = strings.Split(b, ",")
	}
	return &Config{
		Port:         port,
		LogLevel:     logLevel,
		Env:          env,
		DatabaseURL:  dbURL,
		RabbitMQURL:  rabbitURL,
		KafkaBrokers: kafkaBrokers,
	}
}
