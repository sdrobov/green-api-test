package greenapi

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"green-api-test/internal/core/domain"
	"green-api-test/internal/platform/config"
)

func TestClientSendMessageBuildsExpectedUpstreamRequest(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/waInstance110100001/sendMessage/token" {
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}

		if r.Method != http.MethodPost {
			t.Fatalf("unexpected method: %s", r.Method)
		}

		var payload map[string]any
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			t.Fatalf("decode body: %v", err)
		}

		if payload["chatId"] != "79991234567@c.us" {
			t.Fatalf("unexpected chatId: %#v", payload["chatId"])
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"idMessage":"abc"}`))
	}))
	defer server.Close()

	client := NewClient(config.GreenAPIConfig{
		BaseURL:    server.URL,
		InstanceID: "110100001",
		Token:      "token",
		Timeout:    5 * time.Second,
	}, server.Client(), slog.New(slog.NewTextHandler(io.Discard, nil)))

	result, err := client.SendMessage(context.Background(), domain.SendMessageCommand{
		ChatID:  "79991234567@c.us",
		Message: "Hello",
	})
	if err != nil {
		t.Fatalf("SendMessage() error = %v", err)
	}

	if result.IDMessage != "abc" {
		t.Fatalf("unexpected result payload: %#v", result)
	}
}

func TestClientPropagatesUpstreamErrorPayload(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"message":"Unauthorized"}`))
	}))
	defer server.Close()

	client := NewClient(config.GreenAPIConfig{
		BaseURL:    server.URL,
		InstanceID: "110100001",
		Token:      "token",
		Timeout:    5 * time.Second,
	}, server.Client(), slog.New(slog.NewTextHandler(io.Discard, nil)))

	_, err := client.GetSettings(context.Background())
	if err == nil {
		t.Fatal("expected error")
	}

	methodErr, ok := err.(*domain.MethodError)
	if !ok {
		t.Fatalf("expected MethodError, got %T", err)
	}

	if methodErr.StatusCode != http.StatusUnauthorized {
		t.Fatalf("StatusCode = %d, want 401", methodErr.StatusCode)
	}
}

func TestClientRespectsCanceledContext(t *testing.T) {
	t.Parallel()

	client := NewClient(config.GreenAPIConfig{
		BaseURL:    "https://api.green-api.com",
		InstanceID: "110100001",
		Token:      "token",
		Timeout:    5 * time.Second,
	}, &http.Client{Timeout: 5 * time.Second}, slog.New(slog.NewTextHandler(io.Discard, nil)))

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := client.GetSettings(ctx)
	if err == nil {
		t.Fatal("expected context error")
	}

	var methodErr *domain.MethodError
	if !errors.As(err, &methodErr) {
		t.Fatalf("expected MethodError, got %T", err)
	}

	if methodErr.StatusCode != http.StatusServiceUnavailable {
		t.Fatalf("StatusCode = %d, want 503", methodErr.StatusCode)
	}
}
