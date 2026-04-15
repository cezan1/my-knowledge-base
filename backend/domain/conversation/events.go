package conversation

import "knowledge-base/domain/shared"

type MessageAdded struct {
	shared.BaseDomainEvent
	MessageID       MessageId
	ConversationID  ConversationId
}

func NewMessageAdded(messageID MessageId, conversationID ConversationId) MessageAdded {
	return MessageAdded{
		BaseDomainEvent: shared.NewBaseDomainEvent("MessageAdded"),
		MessageID:       messageID,
		ConversationID:  conversationID,
	}
}

func (e MessageAdded) OccurredAt() shared.DateTime {
	return shared.DateTimeFromTime(e.BaseDomainEvent.OccurredAt())
}

func (e MessageAdded) EventType() string {
	return e.BaseDomainEvent.EventType()
}
