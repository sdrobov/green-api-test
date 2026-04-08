package domain

import (
	"net/http"
	"strings"
)

type Action string

const (
	ActionGetSettings      Action = "getSettings"
	ActionGetStateInstance Action = "getStateInstance"
	ActionSendMessage      Action = "sendMessage"
	ActionSendFileByURL    Action = "sendFileByUrl"
)

func ParseAction(raw string) (Action, error) {
	normalized := strings.TrimSpace(raw)

	switch Action(normalized) {
	case ActionGetSettings, ActionGetStateInstance, ActionSendMessage, ActionSendFileByURL:
		return Action(normalized), nil
	default:
		return "", NewMethodError(
			http.StatusBadRequest,
			methodNameOrUnknown(normalized),
			map[string]any{"message": "Unsupported action."},
			nil,
		)
	}
}

func (a Action) MethodName() string {
	return string(a)
}

func (a Action) HTTPMethod() string {
	switch a {
	case ActionGetSettings, ActionGetStateInstance:
		return http.MethodGet
	case ActionSendMessage, ActionSendFileByURL:
		return http.MethodPost
	default:
		return http.MethodPost
	}
}

func methodNameOrUnknown(method string) string {
	if strings.TrimSpace(method) == "" {
		return "unknown"
	}

	return method
}
