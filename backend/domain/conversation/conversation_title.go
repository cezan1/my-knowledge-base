package conversation

import (
	"errors"
)

var ErrInvalidConversationTitle = errors.New("conversation title cannot be empty")

type ConversationTitle struct {
	value string
}

func ConversationTitleFromValue(value string) (ConversationTitle, error) {
	if value == "" {
		return ConversationTitle{}, ErrInvalidConversationTitle
	}
	return ConversationTitle{value: value}, nil
}

func (t ConversationTitle) Value() string {
	return t.value
}

func (t ConversationTitle) String() string {
	return t.value
}
