package conversation

import (
	"errors"
)

var ErrInvalidMessageContent = errors.New("message content cannot be empty")

type MessageContent struct {
	value string
}

func MessageContentFromValue(value string) (MessageContent, error) {
	if value == "" {
		return MessageContent{}, ErrInvalidMessageContent
	}
	return MessageContent{value: value}, nil
}

func (c MessageContent) Value() string {
	return c.value
}

func (c MessageContent) String() string {
	return c.value
}
