package conversation

import (
	"knowledge-base/domain/conversation"
	"knowledge-base/domain/document"
	"knowledge-base/domain/user"
)

type ConversationRepository interface {
	Save(conversation conversation.Conversation) error
	FindByID(id conversation.ConversationId) (*conversation.Conversation, error)
	FindByUserID(userID user.UserId) ([]conversation.Conversation, error)
	Delete(id conversation.ConversationId) error
	UpdateTitle(id conversation.ConversationId, title string) error
}

type MessageRepository interface {
	Save(message conversation.Message) error
	FindByConversationID(conversationID conversation.ConversationId) ([]conversation.Message, error)
	DeleteByConversationID(conversationID conversation.ConversationId) error
}

type MessageHistory struct {
	Role    string
	Content string
}

type AIService interface {
	GenerateResponse(query string, history []MessageHistory, documents []document.Document, modelName string) (AIResponse, error)
	ListModels() ([]string, error)
}

type AIResponse struct {
	Content   string
	Citations []string
	UseModel  string
}
