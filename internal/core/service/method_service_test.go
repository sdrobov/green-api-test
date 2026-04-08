package service

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"testing"

	"green-api-test/internal/core/domain"
)

type greenAPIClientStub struct {
	getSettings      func(context.Context) (domain.GetSettingsResponse, error)
	getStateInstance func(context.Context) (domain.GetStateInstanceResponse, error)
	sendMessage      func(context.Context, domain.SendMessageCommand) (domain.MessageResponse, error)
	sendFileByURL    func(context.Context, domain.SendFileByURLCommand) (domain.MessageResponse, error)
}

func (s greenAPIClientStub) GetSettings(ctx context.Context) (domain.GetSettingsResponse, error) {
	return s.getSettings(ctx)
}

func (s greenAPIClientStub) GetStateInstance(ctx context.Context) (domain.GetStateInstanceResponse, error) {
	return s.getStateInstance(ctx)
}

func (s greenAPIClientStub) SendMessage(ctx context.Context, command domain.SendMessageCommand) (domain.MessageResponse, error) {
	return s.sendMessage(ctx, command)
}

func (s greenAPIClientStub) SendFileByURL(ctx context.Context, command domain.SendFileByURLCommand) (domain.MessageResponse, error) {
	return s.sendFileByURL(ctx, command)
}

func TestMethodServiceSendMessage(t *testing.T) {
	t.Parallel()

	service := NewMethodService(greenAPIClientStub{
		getSettings: func(context.Context) (domain.GetSettingsResponse, error) {
			return domain.GetSettingsResponse{}, errors.New("unexpected call")
		},
		getStateInstance: func(context.Context) (domain.GetStateInstanceResponse, error) {
			return domain.GetStateInstanceResponse{}, errors.New("unexpected call")
		},
		sendFileByURL: func(context.Context, domain.SendFileByURLCommand) (domain.MessageResponse, error) {
			return domain.MessageResponse{}, errors.New("unexpected call")
		},
		sendMessage: func(_ context.Context, command domain.SendMessageCommand) (domain.MessageResponse, error) {
			if command.ChatID != "79991234567@c.us" || command.Message != "Hello" {
				t.Fatalf("unexpected command: %+v", command)
			}

			return domain.MessageResponse{IDMessage: "abc"}, nil
		},
	}, slog.New(slog.NewTextHandler(io.Discard, nil)))

	result, err := service.SendMessage(context.Background(), domain.SendMessageCommand{
		ChatID:  " 79991234567@c.us ",
		Message: " Hello ",
	})
	if err != nil {
		t.Fatalf("SendMessage() error = %v", err)
	}

	if result.IDMessage != "abc" {
		t.Fatalf("IDMessage = %q, want abc", result.IDMessage)
	}
}

func TestMethodServiceGetStateInstance(t *testing.T) {
	t.Parallel()

	service := NewMethodService(greenAPIClientStub{
		getSettings: func(context.Context) (domain.GetSettingsResponse, error) {
			return domain.GetSettingsResponse{}, errors.New("unexpected call")
		},
		getStateInstance: func(context.Context) (domain.GetStateInstanceResponse, error) {
			return domain.GetStateInstanceResponse{StateInstance: domain.InstanceStateAuthorized}, nil
		},
		sendMessage: func(context.Context, domain.SendMessageCommand) (domain.MessageResponse, error) {
			return domain.MessageResponse{}, errors.New("unexpected call")
		},
		sendFileByURL: func(context.Context, domain.SendFileByURLCommand) (domain.MessageResponse, error) {
			return domain.MessageResponse{}, errors.New("unexpected call")
		},
	}, slog.New(slog.NewTextHandler(io.Discard, nil)))

	result, err := service.GetStateInstance(context.Background())
	if err != nil {
		t.Fatalf("GetStateInstance() error = %v", err)
	}

	if result.StateInstance != domain.InstanceStateAuthorized {
		t.Fatalf("StateInstance = %q, want authorized", result.StateInstance)
	}
}

func TestMethodServiceValidatesPayload(t *testing.T) {
	t.Parallel()

	service := NewMethodService(greenAPIClientStub{}, slog.New(slog.NewTextHandler(io.Discard, nil)))

	_, err := service.SendFileByURL(context.Background(), domain.SendFileByURLCommand{
		ChatID:  "",
		URLFile: "https://example.com/file.pdf",
	})
	if err == nil {
		t.Fatal("expected validation error")
	}

	var methodErr *domain.MethodError
	if !errors.As(err, &methodErr) {
		t.Fatalf("expected MethodError, got %T", err)
	}

	if methodErr.Method != "sendFileByUrl" {
		t.Fatalf("Method = %q, want sendFileByUrl", methodErr.Method)
	}
	if methodErr.StatusCode != http.StatusBadRequest {
		t.Fatalf("StatusCode = %d, want 400", methodErr.StatusCode)
	}
}

func TestMethodServiceRespectsCanceledContext(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	service := NewMethodService(greenAPIClientStub{}, slog.New(slog.NewTextHandler(io.Discard, nil)))

	_, err := service.GetSettings(ctx)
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
