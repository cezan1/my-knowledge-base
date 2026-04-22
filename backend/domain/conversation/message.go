package conversation

import (
	"knowledge-base/domain/shared"
)

type Message struct {
	id             MessageId
	conversationId ConversationId
	role           MessageRole
	content        MessageContent
	citations      []Citation
	useModel       string
	createdAt      shared.DateTime
}

type MessageData struct {
	ID             string
	ConversationID string
	Role           string
	Content        string
	Citations      []string
	UseModel       string
	CreatedAt      string
}

func MessageCreate(conversationId ConversationId, role MessageRole,
	content MessageContent, citations []Citation, useModel string) Message {
	return Message{
		id:             MessageIdGenerate(),
		conversationId: conversationId,
		role:           role,
		content:        content,
		citations:      citations,
		useModel:       useModel,
		createdAt:      shared.DateTimeNow(),
	}
}

func MessageReconstitute(data MessageData) (Message, error) {
	role, err := MessageRoleFromValue(data.Role)
	if err != nil {
		return Message{}, err
	}
	content, err := MessageContentFromValue(data.Content)
	if err != nil {
		return Message{}, err
	}
	createdAt, err := shared.DateTimeFromString(data.CreatedAt)
	if err != nil {
		return Message{}, err
	}
	return Message{
		id:             MessageIdFromValue(data.ID),
		conversationId: ConversationIdFromValue(data.ConversationID),
		role:           role,
		content:        content,
		citations:      CitationsFromValues(data.Citations),
		useModel:       data.UseModel,
		createdAt:      createdAt,
	}, nil
}

func (m Message) ID() MessageId {
	return m.id
}

func (m Message) ConversationID() ConversationId {
	return m.conversationId
}

func (m Message) Role() MessageRole {
	return m.role
}

func (m Message) Content() MessageContent {
	return m.content
}

func (m Message) Citations() []Citation {
	return m.citations
}

func (m Message) UseModel() string {
	return m.useModel
}

func (m Message) CreatedAt() shared.DateTime {
	return m.createdAt
}

func (m Message) ToData() MessageData {
	citations := make([]string, len(m.citations))
	for i, c := range m.citations {
		citations[i] = c.Value()
	}
	return MessageData{
		ID:             m.id.Value(),
		ConversationID: m.conversationId.Value(),
		Role:           m.role.Value(),
		Content:        m.content.Value(),
		Citations:      citations,
		UseModel:       m.useModel,
		CreatedAt:      m.createdAt.String(),
	}
}
