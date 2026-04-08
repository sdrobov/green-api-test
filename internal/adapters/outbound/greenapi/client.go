package greenapi

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"green-api-test/internal/core/domain"
	"green-api-test/internal/platform/config"
	"green-api-test/internal/platform/observability"
)

type Client struct {
	baseURL    string
	instanceID string
	token      string
	httpClient *http.Client
	logger     *slog.Logger
}

func NewClient(cfg config.GreenAPIConfig, httpClient *http.Client, logger *slog.Logger) *Client {
	if httpClient == nil {
		httpClient = &http.Client{Timeout: cfg.Timeout}
	}
	if logger == nil {
		logger = slog.Default()
	}

	return &Client{
		baseURL:    strings.TrimRight(cfg.BaseURL, "/"),
		instanceID: cfg.InstanceID,
		token:      cfg.Token,
		httpClient: httpClient,
		logger:     logger,
	}
}

func (c *Client) GetSettings(ctx context.Context) (domain.GetSettingsResponse, error) {
	return execute[domain.GetSettingsResponse](c, ctx, domain.ActionGetSettings, nil)
}

func (c *Client) GetStateInstance(ctx context.Context) (domain.GetStateInstanceResponse, error) {
	return execute[domain.GetStateInstanceResponse](c, ctx, domain.ActionGetStateInstance, nil)
}

func (c *Client) SendMessage(ctx context.Context, command domain.SendMessageCommand) (domain.MessageResponse, error) {
	return execute[domain.MessageResponse](c, ctx, domain.ActionSendMessage, command)
}

func (c *Client) SendFileByURL(ctx context.Context, command domain.SendFileByURLCommand) (domain.MessageResponse, error) {
	return execute[domain.MessageResponse](c, ctx, domain.ActionSendFileByURL, command)
}

func execute[T any](c *Client, ctx context.Context, action domain.Action, payload any) (T, error) {
	var zero T

	if err := ctx.Err(); err != nil {
		return zero, domain.NewContextMethodError(action.MethodName(), err)
	}

	logger := observability.LoggerFromContext(ctx, c.logger).With(
		slog.String("component", "greenapi_client"),
		slog.String("upstream_method", action.MethodName()),
	)
	startedAt := time.Now()

	requestBody, err := marshalPayload(payload)
	if err != nil {
		logger.ErrorContext(ctx, "failed to encode upstream request", slog.Any("error", err))
		return zero, domain.NewMethodError(
			http.StatusInternalServerError,
			action.MethodName(),
			map[string]any{"message": "failed to encode upstream request"},
			err,
		)
	}

	request, err := http.NewRequestWithContext(ctx, action.HTTPMethod(), c.buildURL(action), requestBody)
	if err != nil {
		logger.ErrorContext(ctx, "failed to build upstream request", slog.Any("error", err))
		return zero, domain.NewMethodError(
			http.StatusInternalServerError,
			action.MethodName(),
			map[string]any{"message": "failed to build upstream request"},
			err,
		)
	}
	request.Header.Set("Content-Type", "application/json")

	response, err := c.httpClient.Do(request)
	if err != nil {
		logger.ErrorContext(ctx, "upstream request failed", slog.Any("error", err), slog.Duration("duration", time.Since(startedAt)))
		return zero, domain.NewMethodError(
			http.StatusBadGateway,
			action.MethodName(),
			map[string]any{"message": err.Error()},
			err,
		)
	}
	defer response.Body.Close()

	rawBody, err := io.ReadAll(response.Body)
	if err != nil {
		logger.ErrorContext(ctx, "failed to read upstream response", slog.Any("error", err), slog.Int("status_code", response.StatusCode))
		return zero, domain.NewMethodError(
			http.StatusBadGateway,
			action.MethodName(),
			map[string]any{"message": "failed to read upstream response"},
			err,
		)
	}

	data := parseJSONSafely(rawBody)
	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		logger.WarnContext(ctx, "upstream request returned error status",
			slog.Int("status_code", response.StatusCode),
			slog.Duration("duration", time.Since(startedAt)),
		)
		return zero, domain.NewMethodError(response.StatusCode, action.MethodName(), data, nil)
	}

	result, err := parseSuccessJSON[T](rawBody)
	if err != nil {
		logger.ErrorContext(ctx, "failed to decode upstream response", slog.Any("error", err))
		return zero, domain.NewMethodError(
			http.StatusBadGateway,
			action.MethodName(),
			map[string]any{"message": "failed to decode upstream response"},
			err,
		)
	}

	logger.DebugContext(ctx, "upstream request completed",
		slog.Int("status_code", response.StatusCode),
		slog.Duration("duration", time.Since(startedAt)),
	)

	return result, nil
}

func (c *Client) buildURL(action domain.Action) string {
	return fmt.Sprintf("%s/waInstance%s/%s/%s", c.baseURL, c.instanceID, action.MethodName(), c.token)
}

func marshalPayload(payload any) (io.Reader, error) {
	if payload == nil {
		return nil, nil
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}

	return bytes.NewReader(body), nil
}

func parseJSONSafely(rawBody []byte) any {
	if len(bytes.TrimSpace(rawBody)) == 0 {
		return map[string]any{}
	}

	var data any
	if err := json.Unmarshal(rawBody, &data); err != nil {
		return map[string]any{"raw": string(rawBody)}
	}

	return data
}

func parseSuccessJSON[T any](rawBody []byte) (T, error) {
	var result T

	if len(bytes.TrimSpace(rawBody)) == 0 {
		return result, nil
	}

	if err := json.Unmarshal(rawBody, &result); err != nil {
		return result, err
	}

	return result, nil
}
