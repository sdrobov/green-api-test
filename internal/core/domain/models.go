package domain

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
)

type Result struct {
	Method string `json:"method"`
	Data   any    `json:"data"`
}

type GetSettingsResponse struct {
	Wid                               string `json:"wid"`
	CountryInstance                   string `json:"countryInstance"`
	TypeAccount                       string `json:"typeAccount"`
	WebhookURL                        string `json:"webhookUrl"`
	WebhookURLToken                   string `json:"webhookUrlToken"`
	DelaySendMessagesMilliseconds     int    `json:"delaySendMessagesMilliseconds"`
	MarkIncomingMessagesReaded        string `json:"markIncomingMessagesReaded"`
	MarkIncomingMessagesReadedOnReply string `json:"markIncomingMessagesReadedOnReply"`
	SharedSession                     string `json:"sharedSession"`
	OutgoingWebhook                   string `json:"outgoingWebhook"`
	OutgoingMessageWebhook            string `json:"outgoingMessageWebhook"`
	OutgoingAPIMessageWebhook         string `json:"outgoingAPIMessageWebhook"`
	IncomingWebhook                   string `json:"incomingWebhook"`
	DeviceWebhook                     string `json:"deviceWebhook"`
	StatusInstanceWebhook             string `json:"statusInstanceWebhook"`
	StateWebhook                      string `json:"stateWebhook"`
	EnableMessagesHistory             string `json:"enableMessagesHistory"`
	KeepOnlineStatus                  string `json:"keepOnlineStatus"`
	PollMessageWebhook                string `json:"pollMessageWebhook"`
	IncomingBlockWebhook              string `json:"incomingBlockWebhook"`
	IncomingCallWebhook               string `json:"incomingCallWebhook"`
	EditedMessageWebhook              string `json:"editedMessageWebhook"`
	DeletedMessageWebhook             string `json:"deletedMessageWebhook"`
}

type InstanceState string

const (
	InstanceStateNotAuthorized InstanceState = "notAuthorized"
	InstanceStateAuthorized    InstanceState = "authorized"
	InstanceStateBlocked       InstanceState = "blocked"
	InstanceStateSleepMode     InstanceState = "sleepMode"
	InstanceStateStarting      InstanceState = "starting"
	InstanceStateYellowCard    InstanceState = "yellowCard"
)

type GetStateInstanceResponse struct {
	StateInstance InstanceState `json:"stateInstance"`
}

type MessageResponse struct {
	IDMessage string `json:"idMessage"`
}

type MethodError struct {
	StatusCode int
	Method     string
	Data       any
	Cause      error
}

func NewMethodError(statusCode int, method string, data any, cause error) *MethodError {
	return &MethodError{
		StatusCode: statusCode,
		Method:     methodNameOrUnknown(method),
		Data:       data,
		Cause:      cause,
	}
}

func (e *MethodError) Error() string {
	if e == nil {
		return ""
	}

	if e.Cause != nil {
		return e.Cause.Error()
	}

	if payload, ok := e.Data.(map[string]any); ok {
		if message, ok := payload["message"].(string); ok && message != "" {
			return message
		}
	}

	return fmt.Sprintf("method %s failed", e.Method)
}

func (e *MethodError) Unwrap() error {
	if e == nil {
		return nil
	}

	return e.Cause
}

func NewContextMethodError(method string, err error) error {
	switch {
	case errors.Is(err, context.DeadlineExceeded):
		return NewMethodError(
			http.StatusGatewayTimeout,
			method,
			map[string]any{"message": "request deadline exceeded"},
			err,
		)
	case errors.Is(err, context.Canceled):
		return NewMethodError(
			http.StatusServiceUnavailable,
			method,
			map[string]any{"message": "request canceled"},
			err,
		)
	default:
		return err
	}
}

type SendMessageCommand struct {
	ChatID  string `json:"chatId"`
	Message string `json:"message"`
}

func (c SendMessageCommand) Normalize() SendMessageCommand {
	c.ChatID = strings.TrimSpace(c.ChatID)
	c.Message = strings.TrimSpace(c.Message)
	return c
}

func (c SendMessageCommand) Validate() error {
	if c.ChatID == "" {
		return errors.New("chatId is required.")
	}

	if c.Message == "" {
		return errors.New("message is required.")
	}

	return nil
}

type SendFileByURLCommand struct {
	ChatID   string `json:"chatId"`
	URLFile  string `json:"urlFile"`
	FileName string `json:"fileName"`
	Caption  string `json:"caption,omitempty"`
}

func (c SendFileByURLCommand) Normalize() SendFileByURLCommand {
	c.ChatID = strings.TrimSpace(c.ChatID)
	c.URLFile = strings.TrimSpace(c.URLFile)
	c.FileName = strings.TrimSpace(c.FileName)
	c.Caption = strings.TrimSpace(c.Caption)
	return c
}

func (c SendFileByURLCommand) Validate() error {
	if c.ChatID == "" {
		return errors.New("chatId is required.")
	}

	if c.URLFile == "" {
		return errors.New("urlFile is required.")
	}

	if c.FileName == "" {
		return errors.New("fileName is required.")
	}

	return nil
}
