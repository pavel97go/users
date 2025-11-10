package config

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

type Config struct {
	Env  string
	HTTP HTTPConfig
	DB   DBConfig
	JWT  JWTConfig
}

type HTTPConfig struct {
	Host string
	Port string
}

func (h HTTPConfig) Addr() string {
	if h.Host == "" {
		return ":" + h.Port
	}
	return h.Host + ":" + h.Port
}

type DBConfig struct {
	DSN      string
	Host     string
	Port     string
	User     string
	Password string
	Name     string
	SSLMode  string
}

func (d DBConfig) ConnString() string {
	if d.DSN != "" {
		return d.DSN
	}
	return fmt.Sprintf(
		"postgres://%s:%s@%s:%s/%s?sslmode=%s",
		d.User,
		d.Password,
		d.Host,
		d.Port,
		d.Name,
		d.SSLMode,
	)
}

type JWTConfig struct {
	Secret         string
	AccessTokenTTL time.Duration
	Issuer         string
}

func Load() *Config {
	cfg := &Config{
		Env: getEnv("APP_ENV", "local"),
		HTTP: HTTPConfig{
			Host: getEnv("HTTP_HOST", ""),
			Port: getEnv("HTTP_PORT", "8080"),
		},
		DB: DBConfig{
			DSN:      os.Getenv("DB_DSN"),
			Host:     getEnv("DB_HOST", "localhost"),
			Port:     getEnv("DB_PORT", "5432"),
			User:     getEnv("DB_USER", "user"),
			Password: getEnv("DB_PASSWORD", "password"),
			Name:     getEnv("DB_NAME", "users_db"),
			SSLMode:  getEnv("DB_SSLMODE", "disable"),
		},
		JWT: JWTConfig{
			Secret:         getEnv("JWT_SECRET", ""),
			AccessTokenTTL: getEnvDuration("JWT_ACCESS_TTL", time.Hour*24),
			Issuer:         getEnv("JWT_ISSUER", "users-rewards"),
		},
	}

	validateOrPanic(cfg)
	return cfg
}

func validateOrPanic(cfg *Config) {
	if cfg.HTTP.Port == "" {
		panic("HTTP_PORT is required")
	}

	if cfg.DB.DSN == "" {
		if cfg.DB.Host == "" || cfg.DB.Port == "" || cfg.DB.User == "" || cfg.DB.Name == "" {
			panic("database config is incomplete: set DB_DSN or DB_HOST/DB_PORT/DB_USER/DB_PASSWORD/DB_NAME")
		}
	}

	if cfg.JWT.Secret == "" {
		panic("JWT_SECRET is required")
	}
}

func getEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func getEnvDuration(key string, def time.Duration) time.Duration {
	if v := os.Getenv(key); v != "" {
		d, err := time.ParseDuration(v)
		if err == nil {
			return d
		}
	}
	return def
}

func getEnvInt(key string, def int) int {
	if v := os.Getenv(key); v != "" {
		i, err := strconv.Atoi(v)
		if err == nil {
			return i
		}
	}
	return def
}
