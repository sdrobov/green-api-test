package config

import (
	"os"
	"strings"
	"time"

	"github.com/caarlos0/env/v11"
)

type LookupFunc func(string) (string, bool)

var supportedEnvKeys = []string{
	"PORT",
	"GREEN_API_BASE_URL",
	"GREEN_API_ID_INSTANCE",
	"GREEN_API_TOKEN_INSTANCE",
	"GREEN_API_TIMEOUT",
	"HTTP_READ_HEADER_TIMEOUT",
	"HTTP_READ_TIMEOUT",
	"HTTP_WRITE_TIMEOUT",
	"HTTP_IDLE_TIMEOUT",
	"HTTP_SHUTDOWN_TIMEOUT",
}

type Config struct {
	Port     string         `env:"PORT" envDefault:"3000"`
	GreenAPI GreenAPIConfig `envPrefix:"GREEN_API_"`
	HTTP     HTTPConfig     `envPrefix:"HTTP_"`
}

type GreenAPIConfig struct {
	BaseURL    string        `env:"BASE_URL" envDefault:"https://api.green-api.com"`
	InstanceID string        `env:"ID_INSTANCE,required"`
	Token      string        `env:"TOKEN_INSTANCE,required"`
	Timeout    time.Duration `env:"TIMEOUT" envDefault:"10s"`
}

type HTTPConfig struct {
	ReadHeaderTimeout time.Duration `env:"READ_HEADER_TIMEOUT" envDefault:"5s"`
	ReadTimeout       time.Duration `env:"READ_TIMEOUT" envDefault:"10s"`
	WriteTimeout      time.Duration `env:"WRITE_TIMEOUT" envDefault:"15s"`
	IdleTimeout       time.Duration `env:"IDLE_TIMEOUT" envDefault:"60s"`
	ShutdownTimeout   time.Duration `env:"SHUTDOWN_TIMEOUT" envDefault:"10s"`
}

func Load() (Config, error) {
	return FromLookup(os.LookupEnv)
}

func FromLookup(lookup LookupFunc) (Config, error) {
	cfg, err := env.ParseAsWithOptions[Config](env.Options{
		Environment: environmentFromLookup(lookup),
	})
	if err != nil {
		return Config{}, err
	}

	cfg.GreenAPI.BaseURL = strings.TrimRight(cfg.GreenAPI.BaseURL, "/")
	return cfg, nil
}

func environmentFromLookup(lookup LookupFunc) map[string]string {
	environment := make(map[string]string, len(supportedEnvKeys))

	for _, key := range supportedEnvKeys {
		value, ok := lookup(key)
		if !ok {
			continue
		}

		trimmed := strings.TrimSpace(value)
		if trimmed == "" {
			continue
		}

		environment[key] = trimmed
	}

	return environment
}
