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
}

type MessageRepository interface {
	Save(message conversation.Message) error
	FindByConversationID(conversationID conversation.ConversationId) ([]conversation.Message, error)
}

type AIService interface {
	GenerateResponse(query string, documents []document.Document) (AIResponse, error)
}

type AIResponse struct {
	Content    string
	Citations  []string
}
