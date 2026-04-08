package service

import (
	"context"
	"log/slog"
	"net/http"

	"green-api-test/internal/core/domain"
	"green-api-test/internal/core/ports"
	"green-api-test/internal/platform/observability"
)

type MethodService struct {
	client ports.GreenAPIClient
	logger *slog.Logger
}

func NewMethodService(client ports.GreenAPIClient, logger *slog.Logger) *MethodService {
	if logger == nil {
		logger = slog.Default()
	}

	return &MethodService{client: client, logger: logger}
}

func (s *MethodService) GetSettings(ctx context.Context) (domain.GetSettingsResponse, error) {
	if err := ctx.Err(); err != nil {
		return domain.GetSettingsResponse{}, domain.NewContextMethodError(domain.ActionGetSettings.MethodName(), err)
	}

	logger := observability.LoggerFromContext(ctx, s.logger).With(
		slog.String("component", "method_service"),
		slog.String("method", domain.ActionGetSettings.MethodName()),
	)

	data, err := s.client.GetSettings(ctx)
	if err != nil {
		logger.ErrorContext(ctx, "method execution failed", slog.Any("error", err))
		return domain.GetSettingsResponse{}, err
	}

	return data, nil
}

func (s *MethodService) GetStateInstance(ctx context.Context) (domain.GetStateInstanceResponse, error) {
	if err := ctx.Err(); err != nil {
		return domain.GetStateInstanceResponse{}, domain.NewContextMethodError(domain.ActionGetStateInstance.MethodName(), err)
	}

	logger := observability.LoggerFromContext(ctx, s.logger).With(
		slog.String("component", "method_service"),
		slog.String("method", domain.ActionGetStateInstance.MethodName()),
	)

	data, err := s.client.GetStateInstance(ctx)
	if err != nil {
		logger.ErrorContext(ctx, "method execution failed", slog.Any("error", err))
		return domain.GetStateInstanceResponse{}, err
	}

	return data, nil
}

func (s *MethodService) SendMessage(ctx context.Context, command domain.SendMessageCommand) (domain.MessageResponse, error) {
	if err := ctx.Err(); err != nil {
		return domain.MessageResponse{}, domain.NewContextMethodError(domain.ActionSendMessage.MethodName(), err)
	}

	logger := observability.LoggerFromContext(ctx, s.logger).With(
		slog.String("component", "method_service"),
		slog.String("method", domain.ActionSendMessage.MethodName()),
	)

	command = command.Normalize()
	if err := command.Validate(); err != nil {
		logger.WarnContext(ctx, "request validation failed", slog.Any("error", err))
		return domain.MessageResponse{}, domain.NewMethodError(
			http.StatusBadRequest,
			domain.ActionSendMessage.MethodName(),
			map[string]any{"message": err.Error()},
			err,
		)
	}

	data, err := s.client.SendMessage(ctx, command)
	if err != nil {
		logger.ErrorContext(ctx, "method execution failed", slog.Any("error", err))
		return domain.MessageResponse{}, err
	}

	return data, nil
}

func (s *MethodService) SendFileByURL(ctx context.Context, command domain.SendFileByURLCommand) (domain.MessageResponse, error) {
	if err := ctx.Err(); err != nil {
		return domain.MessageResponse{}, domain.NewContextMethodError(domain.ActionSendFileByURL.MethodName(), err)
	}

	logger := observability.LoggerFromContext(ctx, s.logger).With(
		slog.String("component", "method_service"),
		slog.String("method", domain.ActionSendFileByURL.MethodName()),
	)

	command = command.Normalize()
	if err := command.Validate(); err != nil {
		logger.WarnContext(ctx, "request validation failed", slog.Any("error", err))
		return domain.MessageResponse{}, domain.NewMethodError(
			http.StatusBadRequest,
			domain.ActionSendFileByURL.MethodName(),
			map[string]any{"message": err.Error()},
			err,
		)
	}

	data, err := s.client.SendFileByURL(ctx, command)
	if err != nil {
		logger.ErrorContext(ctx, "method execution failed", slog.Any("error", err))
		return domain.MessageResponse{}, err
	}

	return data, nil
}
