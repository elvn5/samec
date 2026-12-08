package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

type SMTP struct {
	Host     string
	Port     int
	TLSMode  string // implicit | starttls | none
	User     string
	Password string
	From     string
}

type Config struct {
	Env                 string
	HTTPAddr            string
	DatabaseURL         string
	PublicURL           string
	JWTSecret           string
	JWTTTL              time.Duration // access token lifetime
	RefreshTTL          time.Duration // refresh token / session lifetime
	CORSOrigins         []string
	ServiceToken        string
	BotURL              string
	TelegramBotUsername string
	AdminEmail          string
	AdminPassword       string
	SMTP                SMTP
}

func (c Config) IsProduction() bool { return c.Env == "production" || c.Env == "staging" }

func Load() (Config, error) {
	ttl, err := time.ParseDuration(env("JWT_TTL", "15m"))
	if err != nil {
		return Config{}, fmt.Errorf("JWT_TTL: %w", err)
	}
	refreshTTL, err := time.ParseDuration(env("REFRESH_TTL", "720h"))
	if err != nil {
		return Config{}, fmt.Errorf("REFRESH_TTL: %w", err)
	}
	port, err := strconv.Atoi(env("SMTP_PORT", "465"))
	if err != nil {
		return Config{}, fmt.Errorf("SMTP_PORT: %w", err)
	}

	cfg := Config{
		Env:                 env("APP_ENV", "development"),
		HTTPAddr:            env("HTTP_ADDR", ":8080"),
		DatabaseURL:         env("DATABASE_URL", "postgres://erkek:erkek@localhost:5432/erkek?sslmode=disable"),
		PublicURL:           strings.TrimRight(env("PUBLIC_URL", "http://localhost:4200"), "/"),
		JWTSecret:           env("JWT_SECRET", ""),
		JWTTTL:              ttl,
		RefreshTTL:          refreshTTL,
		CORSOrigins:         splitList(env("CORS_ORIGINS", "")),
		ServiceToken:        env("SERVICE_TOKEN", ""),
		BotURL:              strings.TrimRight(env("BOT_URL", ""), "/"),
		TelegramBotUsername: strings.TrimPrefix(env("TELEGRAM_BOT_USERNAME", ""), "@"),
		AdminEmail:          env("ADMIN_EMAIL", ""),
		AdminPassword:       env("ADMIN_PASSWORD", ""),
		SMTP: SMTP{
			Host:     env("SMTP_HOST", ""),
			Port:     port,
			TLSMode:  env("SMTP_TLS", "implicit"),
			User:     env("SMTP_USER", ""),
			Password: env("SMTP_PASSWORD", ""),
			From:     env("SMTP_FROM", ""),
		},
	}
	if cfg.JWTSecret == "" && !cfg.IsProduction() {
		cfg.JWTSecret = "dev-only-insecure-jwt-secret-change-me!!"
	}
	return cfg, cfg.validate()
}

func (c Config) validate() error {
	var errs []error
	if len(c.JWTSecret) < 32 {
		if c.IsProduction() {
			errs = append(errs, errors.New("JWT_SECRET must be at least 32 characters"))
		}
	}
	if c.IsProduction() && c.ServiceToken == "" {
		errs = append(errs, errors.New("SERVICE_TOKEN is required"))
	}
	switch c.SMTP.TLSMode {
	case "implicit", "starttls", "none":
	default:
		errs = append(errs, fmt.Errorf("SMTP_TLS must be implicit|starttls|none, got %q", c.SMTP.TLSMode))
	}
	if c.SMTP.Host != "" && c.SMTP.From == "" {
		errs = append(errs, errors.New("SMTP_FROM is required when SMTP_HOST is set"))
	}
	return errors.Join(errs...)
}

func env(key, def string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return def
}

func splitList(s string) []string {
	var out []string
	for _, p := range strings.Split(s, ",") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}
