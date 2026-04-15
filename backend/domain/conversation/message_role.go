package conversation

import (
	"errors"
	"strings"
)

var ErrInvalidMessageRole = errors.New("invalid message role")

type MessageRole string

const (
	MessageRoleUser      MessageRole = "user"
	MessageRoleAssistant MessageRole = "assistant"
)

func MessageRoleFromValue(value string) (MessageRole, error) {
	switch strings.ToLower(value) {
	case "user":
		return MessageRoleUser, nil
	case "assistant":
		return MessageRoleAssistant, nil
	default:
		return "", ErrInvalidMessageRole
	}
}

func (r MessageRole) Value() string {
	return string(r)
}

func (r MessageRole) IsUser() bool {
	return r == MessageRoleUser
}

func (r MessageRole) IsAssistant() bool {
	return r == MessageRoleAssistant
}
