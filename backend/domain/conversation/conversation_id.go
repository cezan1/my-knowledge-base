package conversation

import "github.com/google/uuid"

type ConversationId struct {
	value string
}

func ConversationIdGenerate() ConversationId {
	return ConversationId{value: uuid.New().String()}
}

func ConversationIdFromValue(value string) ConversationId {
	return ConversationId{value: value}
}

func (id ConversationId) Value() string {
	return id.value
}

func (id ConversationId) String() string {
	return id.value
}

func (id ConversationId) Equals(other ConversationId) bool {
	return id.value == other.value
}
