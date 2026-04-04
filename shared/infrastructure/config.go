package infrastructure

import (
	"fmt"
	"log"

	"github.com/caarlos0/env/v11"
	"github.com/joho/godotenv"
)

type Config struct {
	AppEnv       string `env:"APP_ENV" envDefault:"development"`
	AppName      string `env:"APP_NAME" envDefault:"parkiate"`
	AppPort      int    `env:"APP_PORT" envDefault:"8080"`
	DBHost       string `env:"DB_HOST" envDefault:"localhost"`
	DBPort       int    `env:"DB_PORT" envDefault:"5432"`
	DBUser       string `env:"DB_USER" envDefault:"parkiate"`
	DBPassword   string `env:"DB_PASSWORD"`
	DBName       string `env:"DB_NAME" envDefault:"parkiate_db"`
	AuthJWKSURL  string `env:"AUTH_JWKS_URL" envDefault:"http://localhost:8081/realms/parkiate/protocol/openid-connect/certs"`
	AuthIssuer   string `env:"AUTH_ISSUER" envDefault:"http://localhost:8081/realms/parkiate"`
	AuthAudience string `env:"AUTH_AUDIENCE" envDefault:"parkiate-api"`
	DBSSLMode    string `env:"DB_SSL_MODE" envDefault:"disable"`
}

func LoadConfig() (*Config, error) {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, reading from environment variables")
	}

	cfg := &Config{}
	if err := env.Parse(cfg); err != nil {
		return nil, fmt.Errorf("failed to parse environment variables: %w", err)
	}

	if cfg.DBPassword == "" {
		return nil, fmt.Errorf("DB_PASSWORD environment variable is required")
	}

	return cfg, nil
}

func (c *Config) DSN() string {
	return fmt.Sprintf("postgres://%s:%s@%s:%d/%s?sslmode=%s",
		c.DBUser, c.DBPassword, c.DBHost, c.DBPort, c.DBName, c.DBSSLMode)
}
