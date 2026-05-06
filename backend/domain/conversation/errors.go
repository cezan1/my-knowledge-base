package conversation

import (
	"fmt"
)

type ConversationError interface {
	error
	ErrorType() string
}

type ConversationNotFoundError struct {
	ConversationID ConversationId
}

func (e *ConversationNotFoundError) Error() string {
	return fmt.Sprintf("conversation not found: %s", e.ConversationID.Value())
}

func (e *ConversationNotFoundError) ErrorType() string {
	return "ConversationNotFoundError"
}

type MessageNotFoundError struct {
	MessageID MessageId
}

func (e *MessageNotFoundError) Error() string {
	return fmt.Sprintf("message not found: %s", e.MessageID.Value())
}

func (e *MessageNotFoundError) ErrorType() string {
	return "MessageNotFoundError"
}

type ConversationTitleInvalidError struct {
	Title string
}

func (e *ConversationTitleInvalidError) Error() string {
	return fmt.Sprintf("invalid conversation title: %s", e.Title)
}

func (e *ConversationTitleInvalidError) ErrorType() string {
	return "ConversationTitleInvalidError"
}
