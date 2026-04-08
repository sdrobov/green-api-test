package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"

	"green-api-test/internal/core/domain"
)

type executorStub struct {
	getSettings      func(context.Context) (domain.GetSettingsResponse, error)
	getStateInstance func(context.Context) (domain.GetStateInstanceResponse, error)
	sendMessage      func(context.Context, domain.SendMessageCommand) (domain.MessageResponse, error)
	sendFileByURL    func(context.Context, domain.SendFileByURLCommand) (domain.MessageResponse, error)
}

func (s executorStub) GetSettings(ctx context.Context) (domain.GetSettingsResponse, error) {
	return s.getSettings(ctx)
}

func (s executorStub) GetStateInstance(ctx context.Context) (domain.GetStateInstanceResponse, error) {
	return s.getStateInstance(ctx)
}

func (s executorStub) SendMessage(ctx context.Context, command domain.SendMessageCommand) (domain.MessageResponse, error) {
	return s.sendMessage(ctx, command)
}

func (s executorStub) SendFileByURL(ctx context.Context, command domain.SendFileByURLCommand) (domain.MessageResponse, error) {
	return s.sendFileByURL(ctx, command)
}

func TestHandlerGetSettingsEndpoint(t *testing.T) {
	t.Parallel()

	handler := newHandlerWithAssets(fstest.MapFS{}, executorStub{
		getSettings: func(_ context.Context) (domain.GetSettingsResponse, error) {
			return domain.GetSettingsResponse{Wid: "79991234567"}, nil
		},
		getStateInstance: func(context.Context) (domain.GetStateInstanceResponse, error) {
			return domain.GetStateInstanceResponse{}, errors.New("unexpected call")
		},
		sendMessage: func(context.Context, domain.SendMessageCommand) (domain.MessageResponse, error) {
			return domain.MessageResponse{}, errors.New("unexpected call")
		},
		sendFileByURL: func(context.Context, domain.SendFileByURLCommand) (domain.MessageResponse, error) {
			return domain.MessageResponse{}, errors.New("unexpected call")
		},
	}, slog.New(slog.NewTextHandler(io.Discard, nil)))

	request := httptest.NewRequest(http.MethodPost, "/api/methods/getSettings", nil)
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", response.Code)
	}

	var result domain.Result
	if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil {
		t.Fatalf("decode response: %v", err)
	}

	if result.Method != "getSettings" {
		t.Fatalf("Method = %q, want getSettings", result.Method)
	}

	data, ok := result.Data.(map[string]any)
	if !ok {
		t.Fatalf("unexpected data type: %T", result.Data)
	}

	if data["wid"] != "79991234567" {
		t.Fatalf("wid = %#v, want 79991234567", data["wid"])
	}

	if response.Header().Get(requestIDHeader) == "" {
		t.Fatal("expected request id header")
	}
}

func TestHandlerGetStateInstanceEndpoint(t *testing.T) {
	t.Parallel()

	handler := newHandlerWithAssets(fstest.MapFS{}, executorStub{
		getSettings: func(context.Context) (domain.GetSettingsResponse, error) {
			return domain.GetSettingsResponse{}, errors.New("unexpected call")
		},
		getStateInstance: func(_ context.Context) (domain.GetStateInstanceResponse, error) {
			return domain.GetStateInstanceResponse{StateInstance: domain.InstanceStateAuthorized}, nil
		},
		sendMessage: func(context.Context, domain.SendMessageCommand) (domain.MessageResponse, error) {
			return domain.MessageResponse{}, errors.New("unexpected call")
		},
		sendFileByURL: func(context.Context, domain.SendFileByURLCommand) (domain.MessageResponse, error) {
			return domain.MessageResponse{}, errors.New("unexpected call")
		},
	}, slog.New(slog.NewTextHandler(io.Discard, nil)))

	request := httptest.NewRequest(http.MethodPost, "/api/methods/getStateInstance", strings.NewReader("{}"))
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", response.Code)
	}

	var result domain.Result
	if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil {
		t.Fatalf("decode response: %v", err)
	}

	data, ok := result.Data.(map[string]any)
	if !ok {
		t.Fatalf("unexpected data type: %T", result.Data)
	}

	if data["stateInstance"] != string(domain.InstanceStateAuthorized) {
		t.Fatalf("stateInstance = %#v, want authorized", data["stateInstance"])
	}
}

func TestHandlerSendMessageEndpoint(t *testing.T) {
	t.Parallel()

	handler := newHandlerWithAssets(fstest.MapFS{}, executorStub{
		getSettings: func(context.Context) (domain.GetSettingsResponse, error) {
			return domain.GetSettingsResponse{}, errors.New("unexpected call")
		},
		getStateInstance: func(context.Context) (domain.GetStateInstanceResponse, error) {
			return domain.GetStateInstanceResponse{}, errors.New("unexpected call")
		},
		sendMessage: func(_ context.Context, command domain.SendMessageCommand) (domain.MessageResponse, error) {
			if command.ChatID != "79991234567@c.us" {
				t.Fatalf("unexpected chatId: %q", command.ChatID)
			}
			if command.Message != "Hello" {
				t.Fatalf("unexpected message: %q", command.Message)
			}

			return domain.MessageResponse{IDMessage: "abc"}, nil
		},
		sendFileByURL: func(context.Context, domain.SendFileByURLCommand) (domain.MessageResponse, error) {
			return domain.MessageResponse{}, errors.New("unexpected call")
		},
	}, slog.New(slog.NewTextHandler(io.Discard, nil)))

	request := httptest.NewRequest(http.MethodPost, "/api/methods/sendMessage", strings.NewReader(`{"chatId":"79991234567@c.us","message":"Hello"}`))
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", response.Code)
	}

	var result domain.Result
	if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil {
		t.Fatalf("decode response: %v", err)
	}

	if result.Method != "sendMessage" {
		t.Fatalf("Method = %q, want sendMessage", result.Method)
	}
}

func TestHandlerSendFileByURLEndpoint(t *testing.T) {
	t.Parallel()

	handler := newHandlerWithAssets(fstest.MapFS{}, executorStub{
		getSettings: func(context.Context) (domain.GetSettingsResponse, error) {
			return domain.GetSettingsResponse{}, errors.New("unexpected call")
		},
		getStateInstance: func(context.Context) (domain.GetStateInstanceResponse, error) {
			return domain.GetStateInstanceResponse{}, errors.New("unexpected call")
		},
		sendMessage: func(context.Context, domain.SendMessageCommand) (domain.MessageResponse, error) {
			return domain.MessageResponse{}, errors.New("unexpected call")
		},
		sendFileByURL: func(_ context.Context, command domain.SendFileByURLCommand) (domain.MessageResponse, error) {
			if command.ChatID != "79991234567@c.us" {
				t.Fatalf("unexpected chatId: %q", command.ChatID)
			}
			if command.URLFile != "https://example.com/file.pdf" {
				t.Fatalf("unexpected urlFile: %q", command.URLFile)
			}
			if command.FileName != "file.pdf" {
				t.Fatalf("unexpected fileName: %q", command.FileName)
			}

			return domain.MessageResponse{IDMessage: "file-id"}, nil
		},
	}, slog.New(slog.NewTextHandler(io.Discard, nil)))

	request := httptest.NewRequest(http.MethodPost, "/api/methods/sendFileByUrl", strings.NewReader(`{"chatId":"79991234567@c.us","urlFile":"https://example.com/file.pdf","fileName":"file.pdf"}`))
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", response.Code)
	}

	var result domain.Result
	if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil {
		t.Fatalf("decode response: %v", err)
	}

	if result.Method != "sendFileByUrl" {
		t.Fatalf("Method = %q, want sendFileByUrl", result.Method)
	}
}

func TestHandlerRejectsInvalidJSON(t *testing.T) {
	t.Parallel()

	handler := newHandlerWithAssets(fstest.MapFS{}, executorStub{
		getSettings: func(context.Context) (domain.GetSettingsResponse, error) {
			return domain.GetSettingsResponse{}, errors.New("unexpected call")
		},
		getStateInstance: func(context.Context) (domain.GetStateInstanceResponse, error) {
			return domain.GetStateInstanceResponse{}, errors.New("unexpected call")
		},
		sendMessage: func(context.Context, domain.SendMessageCommand) (domain.MessageResponse, error) {
			return domain.MessageResponse{}, errors.New("unexpected call")
		},
		sendFileByURL: func(context.Context, domain.SendFileByURLCommand) (domain.MessageResponse, error) {
			return domain.MessageResponse{}, errors.New("unexpected call")
		},
	}, slog.New(slog.NewTextHandler(io.Discard, nil)))

	request := httptest.NewRequest(http.MethodPost, "/api/methods/sendMessage", strings.NewReader(`{"chatId":"79991234567@c.us"`))
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", response.Code)
	}
}

func TestHandlerServesStaticFiles(t *testing.T) {
	t.Parallel()

	handler := newHandlerWithAssets(fstest.MapFS{
		"index.html": &fstest.MapFile{Data: []byte("<h1>ok</h1>")},
	}, executorStub{
		getSettings: func(context.Context) (domain.GetSettingsResponse, error) {
			return domain.GetSettingsResponse{}, nil
		},
		getStateInstance: func(context.Context) (domain.GetStateInstanceResponse, error) {
			return domain.GetStateInstanceResponse{}, nil
		},
		sendMessage: func(context.Context, domain.SendMessageCommand) (domain.MessageResponse, error) {
			return domain.MessageResponse{}, nil
		},
		sendFileByURL: func(context.Context, domain.SendFileByURLCommand) (domain.MessageResponse, error) {
			return domain.MessageResponse{}, nil
		},
	}, slog.New(slog.NewTextHandler(io.Discard, nil)))

	request := httptest.NewRequest(http.MethodGet, "/", nil)
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", response.Code)
	}

	if body := response.Body.String(); body != "<h1>ok</h1>" {
		t.Fatalf("body = %q, want static content", body)
	}
}

func TestHandlerRecoversFromPanic(t *testing.T) {
	t.Parallel()

	handler := newHandlerWithAssets(fstest.MapFS{}, executorStub{
		getSettings: func(context.Context) (domain.GetSettingsResponse, error) {
			return domain.GetSettingsResponse{}, errors.New("unexpected call")
		},
		getStateInstance: func(context.Context) (domain.GetStateInstanceResponse, error) {
			panic("boom")
		},
		sendMessage: func(context.Context, domain.SendMessageCommand) (domain.MessageResponse, error) {
			return domain.MessageResponse{}, errors.New("unexpected call")
		},
		sendFileByURL: func(context.Context, domain.SendFileByURLCommand) (domain.MessageResponse, error) {
			return domain.MessageResponse{}, errors.New("unexpected call")
		},
	}, slog.New(slog.NewTextHandler(io.Discard, nil)))

	request := httptest.NewRequest(http.MethodPost, "/api/methods/getStateInstance", strings.NewReader("{}"))
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500", response.Code)
	}
}

func TestHandlerReturnsContextError(t *testing.T) {
	t.Parallel()

	handler := newHandlerWithAssets(fstest.MapFS{}, executorStub{
		getSettings: func(context.Context) (domain.GetSettingsResponse, error) {
			return domain.GetSettingsResponse{}, errors.New("unexpected call")
		},
		getStateInstance: func(context.Context) (domain.GetStateInstanceResponse, error) {
			return domain.GetStateInstanceResponse{}, errors.New("unexpected call")
		},
		sendMessage: func(context.Context, domain.SendMessageCommand) (domain.MessageResponse, error) {
			return domain.MessageResponse{}, errors.New("unexpected call")
		},
		sendFileByURL: func(context.Context, domain.SendFileByURLCommand) (domain.MessageResponse, error) {
			return domain.MessageResponse{}, errors.New("unexpected call")
		},
	}, slog.New(slog.NewTextHandler(io.Discard, nil)))

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	request := httptest.NewRequest(http.MethodPost, "/api/methods/getStateInstance", strings.NewReader("{}"))
	request = request.WithContext(ctx)
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want 503", response.Code)
	}
}
