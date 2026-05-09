package conversation

import "github.com/google/uuid"

type MessageId struct {
	value string
}

func MessageIdGenerate() MessageId {
	return MessageId{value: uuid.New().String()}
}

func MessageIdFromValue(value string) MessageId {
	return MessageId{value: value}
}

func (id MessageId) Value() string {
	return id.value
}

func (id MessageId) String() string {
	return id.value
}
