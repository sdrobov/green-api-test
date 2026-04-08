package httpapi

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"mime"
	"net/http"
	"path"
	"strconv"
	"strings"
	"time"

	"green-api-test/internal/core/domain"
	"green-api-test/internal/platform/observability"
)

const requestIDHeader = "X-Request-Id"

type MethodExecutor interface {
	GetSettings(ctx context.Context) (domain.GetSettingsResponse, error)
	GetStateInstance(ctx context.Context) (domain.GetStateInstanceResponse, error)
	SendMessage(ctx context.Context, command domain.SendMessageCommand) (domain.MessageResponse, error)
	SendFileByURL(ctx context.Context, command domain.SendFileByURLCommand) (domain.MessageResponse, error)
}

type Handler struct {
	assets   fs.FS
	executor MethodExecutor
	logger   *slog.Logger
}

func NewHandler(executor MethodExecutor, logger *slog.Logger) (http.Handler, error) {
	assets, err := frontendFS()
	if err != nil {
		return nil, err
	}

	return newHandlerWithAssets(assets, executor, logger), nil
}

func newHandlerWithAssets(assets fs.FS, executor MethodExecutor, logger *slog.Logger) http.Handler {
	if logger == nil {
		logger = slog.New(slog.NewTextHandler(io.Discard, nil))
	}

	handler := &Handler{
		assets:   assets,
		executor: executor,
		logger:   logger,
	}

	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/methods/getSettings", handler.handleGetSettings)
	mux.HandleFunc("POST /api/methods/getStateInstance", handler.handleGetStateInstance)
	mux.HandleFunc("POST /api/methods/sendMessage", handler.handleSendMessage)
	mux.HandleFunc("POST /api/methods/sendFileByUrl", handler.handleSendFileByURL)
	mux.HandleFunc("GET /", handler.handleStatic)
	mux.HandleFunc("GET /index.html", handler.handleStatic)
	mux.HandleFunc("GET /styles.css", handler.handleStatic)
	mux.HandleFunc("GET /src/", handler.handleStatic)

	return handler.withRequestLogging(handler.withRecovery(mux))
}

func (h *Handler) handleGetSettings(w http.ResponseWriter, r *http.Request) {
	ctx, ok := h.ensureRequestContext(w, r, domain.ActionGetSettings.MethodName())
	if !ok {
		return
	}

	result, err := h.executor.GetSettings(ctx)
	if err != nil {
		h.writeMethodError(w, ctx, domain.ActionGetSettings.MethodName(), err)
		return
	}

	h.writeJSON(w, ctx, http.StatusOK, domain.Result{
		Method: domain.ActionGetSettings.MethodName(),
		Data:   result,
	})
}

func (h *Handler) handleGetStateInstance(w http.ResponseWriter, r *http.Request) {
	ctx, ok := h.ensureRequestContext(w, r, domain.ActionGetStateInstance.MethodName())
	if !ok {
		return
	}

	result, err := h.executor.GetStateInstance(ctx)
	if err != nil {
		h.writeMethodError(w, ctx, domain.ActionGetStateInstance.MethodName(), err)
		return
	}

	h.writeJSON(w, ctx, http.StatusOK, domain.Result{
		Method: domain.ActionGetStateInstance.MethodName(),
		Data:   result,
	})
}

func (h *Handler) handleSendMessage(w http.ResponseWriter, r *http.Request) {
	ctx, ok := h.ensureRequestContext(w, r, domain.ActionSendMessage.MethodName())
	if !ok {
		return
	}

	command, err := decodeBody[domain.SendMessageCommand](w, r, domain.ActionSendMessage.MethodName())
	if err != nil {
		h.writeMethodError(w, ctx, domain.ActionSendMessage.MethodName(), err)
		return
	}

	result, err := h.executor.SendMessage(ctx, command)
	if err != nil {
		h.writeMethodError(w, ctx, domain.ActionSendMessage.MethodName(), err)
		return
	}

	h.writeJSON(w, ctx, http.StatusOK, domain.Result{
		Method: domain.ActionSendMessage.MethodName(),
		Data:   result,
	})
}

func (h *Handler) handleSendFileByURL(w http.ResponseWriter, r *http.Request) {
	ctx, ok := h.ensureRequestContext(w, r, domain.ActionSendFileByURL.MethodName())
	if !ok {
		return
	}

	command, err := decodeBody[domain.SendFileByURLCommand](w, r, domain.ActionSendFileByURL.MethodName())
	if err != nil {
		h.writeMethodError(w, ctx, domain.ActionSendFileByURL.MethodName(), err)
		return
	}

	result, err := h.executor.SendFileByURL(ctx, command)
	if err != nil {
		h.writeMethodError(w, ctx, domain.ActionSendFileByURL.MethodName(), err)
		return
	}

	h.writeJSON(w, ctx, http.StatusOK, domain.Result{
		Method: domain.ActionSendFileByURL.MethodName(),
		Data:   result,
	})
}

func (h *Handler) ensureRequestContext(w http.ResponseWriter, r *http.Request, method string) (context.Context, bool) {
	ctx := r.Context()
	if err := ctx.Err(); err != nil {
		h.writeMethodError(w, ctx, method, domain.NewContextMethodError(method, err))
		return nil, false
	}

	return ctx, true
}

func (h *Handler) handleStatic(w http.ResponseWriter, r *http.Request) {
	if err := r.Context().Err(); err != nil {
		h.writeMethodError(w, r.Context(), "static", domain.NewContextMethodError("static", err))
		return
	}

	filePath, ok := h.resolveStaticFile(r.URL.Path)
	if !ok {
		h.writeJSON(w, r.Context(), http.StatusNotFound, map[string]any{"message": "Not found."})
		return
	}

	content, err := fs.ReadFile(h.assets, filePath)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			h.writeJSON(w, r.Context(), http.StatusNotFound, map[string]any{"message": "Not found."})
			return
		}

		observability.LoggerFromContext(r.Context(), h.logger).ErrorContext(
			r.Context(),
			"failed to read static file",
			slog.String("path", filePath),
			slog.Any("error", err),
		)
		h.writeJSON(w, r.Context(), http.StatusInternalServerError, map[string]any{"message": "Internal server error."})
		return
	}

	contentType := mime.TypeByExtension(path.Ext(filePath))
	if contentType == "" {
		contentType = "text/plain; charset=utf-8"
	}

	w.Header().Set("Content-Type", contentType)
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(content)
}

func (h *Handler) resolveStaticFile(requestPath string) (string, bool) {
	cleanPath := path.Clean("/" + requestPath)

	switch {
	case cleanPath == "/" || cleanPath == "/index.html":
		return "index.html", true
	case cleanPath == "/styles.css":
		return "styles.css", true
	case strings.HasPrefix(cleanPath, "/src/") && path.Ext(cleanPath) == ".js":
		return strings.TrimPrefix(cleanPath, "/"), true
	default:
		return "", false
	}
}

func (h *Handler) writeMethodError(w http.ResponseWriter, ctx context.Context, action string, err error) {
	var methodErr *domain.MethodError
	if errors.As(err, &methodErr) {
		if methodErr.StatusCode >= http.StatusInternalServerError {
			observability.LoggerFromContext(ctx, h.logger).ErrorContext(
				ctx,
				"request failed",
				slog.String("method", methodErr.Method),
				slog.Int("status_code", methodErr.StatusCode),
				slog.Any("error", err),
			)
		}

		h.writeJSON(w, ctx, methodErr.StatusCode, domain.Result{
			Method: methodErr.Method,
			Data:   methodErr.Data,
		})
		return
	}

	observability.LoggerFromContext(ctx, h.logger).ErrorContext(
		ctx,
		"unexpected request failure",
		slog.String("method", action),
		slog.Any("error", err),
	)

	h.writeJSON(w, ctx, http.StatusInternalServerError, domain.Result{
		Method: action,
		Data:   map[string]any{"message": "Internal server error."},
	})
}

func (h *Handler) writeJSON(w http.ResponseWriter, ctx context.Context, statusCode int, body any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(statusCode)

	if err := json.NewEncoder(w).Encode(body); err != nil {
		observability.LoggerFromContext(ctx, h.logger).ErrorContext(ctx, "failed to write response", slog.Any("error", err))
	}
}

func (h *Handler) withRequestLogging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestID := resolveRequestID(r.Header.Get(requestIDHeader))
		requestLogger := h.logger.With(
			slog.String("request_id", requestID),
			slog.String("http_method", r.Method),
			slog.String("path", r.URL.Path),
			slog.String("remote_addr", r.RemoteAddr),
		)

		ctx := observability.WithRequestID(r.Context(), requestID)
		ctx = observability.WithLogger(ctx, requestLogger)
		r = r.WithContext(ctx)

		w.Header().Set(requestIDHeader, requestID)
		responseWriter := &statusWriter{ResponseWriter: w, statusCode: http.StatusOK}
		startedAt := time.Now()

		next.ServeHTTP(responseWriter, r)

		requestLogger.InfoContext(ctx, "request completed",
			slog.Int("status_code", responseWriter.statusCode),
			slog.Duration("duration", time.Since(startedAt)),
		)
	})
}

func (h *Handler) withRecovery(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if recovered := recover(); recovered != nil {
				observability.LoggerFromContext(r.Context(), h.logger).ErrorContext(
					r.Context(),
					"panic recovered",
					slog.Any("panic", recovered),
				)

				h.writeJSON(w, r.Context(), http.StatusInternalServerError, domain.Result{
					Method: "unknown",
					Data:   map[string]any{"message": "Internal server error."},
				})
			}
		}()

		next.ServeHTTP(w, r)
	})
}

type statusWriter struct {
	http.ResponseWriter
	statusCode int
}

func (w *statusWriter) WriteHeader(statusCode int) {
	w.statusCode = statusCode
	w.ResponseWriter.WriteHeader(statusCode)
}

func decodeBody[T any](w http.ResponseWriter, r *http.Request, method string) (T, error) {
	var payload T

	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	defer r.Body.Close()

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&payload); err != nil {
		if errors.Is(err, io.EOF) {
			return payload, nil
		}

		return payload, domain.NewMethodError(
			http.StatusBadRequest,
			method,
			map[string]any{"message": fmt.Sprintf("invalid JSON body: %v", err)},
			err,
		)
	}

	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return payload, domain.NewMethodError(
			http.StatusBadRequest,
			method,
			map[string]any{"message": "request body must contain a single JSON object"},
			err,
		)
	}

	return payload, nil
}

func resolveRequestID(candidate string) string {
	trimmed := strings.TrimSpace(candidate)
	if trimmed != "" {
		return trimmed
	}

	buffer := make([]byte, 16)
	if _, err := rand.Read(buffer); err != nil {
		return strconv.FormatInt(time.Now().UnixNano(), 36)
	}

	return hex.EncodeToString(buffer)
}
