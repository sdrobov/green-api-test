package config

import (
	"testing"
	"time"
)

func TestFromLookupUsesDefaultsAndRequiredEnv(t *testing.T) {
	t.Parallel()

	lookup := func(key string) (string, bool) {
		values := map[string]string{
			"GREEN_API_ID_INSTANCE":    "110100001",
			"GREEN_API_TOKEN_INSTANCE": "token",
		}

		value, ok := values[key]
		return value, ok
	}

	cfg, err := FromLookup(lookup)
	if err != nil {
		t.Fatalf("FromLookup() error = %v", err)
	}

	if cfg.Port != "3000" {
		t.Fatalf("Port = %q, want 3000", cfg.Port)
	}

	if cfg.GreenAPI.BaseURL != "https://api.green-api.com" {
		t.Fatalf("BaseURL = %q, want default", cfg.GreenAPI.BaseURL)
	}

	if cfg.GreenAPI.Timeout != 10*time.Second {
		t.Fatalf("Timeout = %v, want 10s", cfg.GreenAPI.Timeout)
	}

	if cfg.GreenAPI.InstanceID != "110100001" || cfg.GreenAPI.Token != "token" {
		t.Fatalf("credentials not loaded: %+v", cfg.GreenAPI)
	}

}

func TestFromLookupRejectsInvalidDuration(t *testing.T) {
	t.Parallel()

	lookup := func(key string) (string, bool) {
		values := map[string]string{
			"GREEN_API_ID_INSTANCE":    "110100001",
			"GREEN_API_TOKEN_INSTANCE": "token",
			"GREEN_API_TIMEOUT":        "nope",
		}

		value, ok := values[key]
		return value, ok
	}

	if _, err := FromLookup(lookup); err == nil {
		t.Fatal("expected error for invalid duration")
	}
}
