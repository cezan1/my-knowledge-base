package conversation

import (
	"knowledge-base/domain/shared"
	"knowledge-base/domain/user"
)

type Conversation struct {
	id         ConversationId
	userId     user.UserId
	title      ConversationTitle
	modelName  string
	messages   []Message
	createdAt  shared.DateTime
	deletedAt  *shared.DateTime
}

type ConversationData struct {
	ID        string
	UserID    string
	Title     string
	ModelName string
	CreatedAt string
	DeletedAt *string
}

func ConversationCreate(userId user.UserId, title ConversationTitle, modelName string) Conversation {
	return Conversation{
		id:         ConversationIdGenerate(),
		userId:     userId,
		title:      title,
		modelName:  modelName,
		messages:   []Message{},
		createdAt:  shared.DateTimeNow(),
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
	modelName := data.ModelName
	var deletedAt *shared.DateTime
	if data.DeletedAt != nil && *data.DeletedAt != "" {
		dt, err := shared.DateTimeFromString(*data.DeletedAt)
		if err == nil {
			deletedAt = &dt
		}
	}
	return Conversation{
		id:         ConversationIdFromValue(data.ID),
		userId:     user.UserIdFromValue(data.UserID),
		title:      title,
		modelName:  modelName,
		messages:   messages,
		createdAt:  createdAt,
		deletedAt:  deletedAt,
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

func (c Conversation) ModelName() string {
	return c.modelName
}

func (c Conversation) Messages() []Message {
	return c.messages
}

func (c Conversation) CreatedAt() shared.DateTime {
	return c.createdAt
}

func (c Conversation) IsDeleted() bool {
	return c.deletedAt != nil
}

func (c Conversation) DeletedAt() *shared.DateTime {
	return c.deletedAt
}

func (c *Conversation) MarkAsDeleted() {
	now := shared.DateTimeNow()
	c.deletedAt = &now
}

func (c *Conversation) AddMessage(role MessageRole, content MessageContent, citations []Citation, useModel string) Message {
	message := MessageCreate(c.id, role, content, citations, useModel)
	c.messages = append(c.messages, message)
	return message
}

func (c *Conversation) UpdateTitle(newTitle ConversationTitle) {
	c.title = newTitle
}

func (c Conversation) ToData() ConversationData {
	return ConversationData{
		ID:        c.id.Value(),
		UserID:    c.userId.Value(),
		Title:     c.title.Value(),
		ModelName: c.modelName,
		CreatedAt: c.createdAt.String(),
	}
}
