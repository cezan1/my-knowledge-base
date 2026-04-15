package conversation

import (
	"knowledge-base/domain/shared"
	"knowledge-base/domain/user"
)

type Conversation struct {
	id        ConversationId
	userId    user.UserId
	title     ConversationTitle
	messages  []Message
	createdAt shared.DateTime
}

type ConversationData struct {
	ID        string
	UserID    string
	Title     string
	CreatedAt string
}

func ConversationCreate(userId user.UserId, title ConversationTitle) Conversation {
	return Conversation{
		id:        ConversationIdGenerate(),
		userId:    userId,
		title:     title,
		messages:  []Message{},
		createdAt: shared.DateTimeNow(),
	}
}

func ConversationReconstitute(data ConversationData, messages []Message) (Conversation, error) {
	title, err := ConversationTitleFromValue(data.Title)
	if err != nil {
		return Conversation{}, err
	}
	createdAt, err := shared.DateTimeFromString(data.CreatedAt)
	if err != nil {
		return Conversation{}, err
	}
	return Conversation{
		id:        ConversationIdFromValue(data.ID),
		userId:    user.UserIdFromValue(data.UserID),
		title:     title,
		messages:  messages,
		createdAt: createdAt,
	}, nil
}

func (c Conversation) ID() ConversationId {
	return c.id
}

func (c Conversation) UserID() user.UserId {
	return c.userId
}

func (c Conversation) Title() ConversationTitle {
	return c.title
}

func (c Conversation) Messages() []Message {
	return c.messages
}

func (c Conversation) CreatedAt() shared.DateTime {
	return c.createdAt
}

func (c *Conversation) AddMessage(role MessageRole, content MessageContent, citations []Citation) Message {
	message := MessageCreate(c.id, role, content, citations)
	c.messages = append(c.messages, message)
	return message
}

func (c Conversation) ToData() ConversationData {
	return ConversationData{
		ID:        c.id.Value(),
		UserID:    c.userId.Value(),
		Title:     c.title.Value(),
		CreatedAt: c.createdAt.String(),
	}
}
