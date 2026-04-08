package ports

import (
	"context"

	"green-api-test/internal/core/domain"
)

type GreenAPIClient interface {
	GetSettings(ctx context.Context) (domain.GetSettingsResponse, error)
	GetStateInstance(ctx context.Context) (domain.GetStateInstanceResponse, error)
	SendMessage(ctx context.Context, command domain.SendMessageCommand) (domain.MessageResponse, error)
	SendFileByURL(ctx context.Context, command domain.SendFileByURLCommand) (domain.MessageResponse, error)
}
