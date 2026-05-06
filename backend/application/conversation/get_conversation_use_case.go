package conversation

import (
	"knowledge-base/domain/conversation"
	"knowledge-base/domain/shared"
)

type GetConversationCommand struct {
	ConversationID string
}

type GetConversationResult struct {
	ID        string      `json:"id"`
	Title     string      `json:"title"`
	CreatedAt string      `json:"createdAt"`
	Messages  []MessageDTO `json:"messages"`
}

type MessageDTO struct {
	ID        string   `json:"id"`
	Role      string   `json:"role"`
	Content   string   `json:"content"`
	Citations []string `json:"citations"`
	CreatedAt string   `json:"createdAt"`
}

type GetConversationUseCase struct {
	conversationRepository ConversationRepository
	messageRepository      MessageRepository
}

func NewGetConversationUseCase(conversationRepository ConversationRepository, messageRepository MessageRepository) *GetConversationUseCase {
	return &GetConversationUseCase{
		conversationRepository: conversationRepository,
		messageRepository:      messageRepository,
	}
}

func (uc *GetConversationUseCase) Execute(cmd GetConversationCommand) (shared.Result[GetConversationResult, conversation.ConversationError], error) {
	conv, err := uc.conversationRepository.FindByID(conversation.ConversationIdFromValue(cmd.ConversationID))
	if err != nil {
		return shared.Err[GetConversationResult, conversation.ConversationError](&conversation.ConversationNotFoundError{}), err
	}

	if conv == nil {
		return shared.Err[GetConversationResult, conversation.ConversationError](&conversation.ConversationNotFoundError{ConversationID: conversation.ConversationIdFromValue(cmd.ConversationID)}), nil
	}

	messages, err := uc.messageRepository.FindByConversationID(conversation.ConversationIdFromValue(cmd.ConversationID))
	if err != nil {
		return shared.Err[GetConversationResult, conversation.ConversationError](&conversation.ConversationNotFoundError{}), err
	}

	messageDTOs := make([]MessageDTO, len(messages))
	for i, msg := range messages {
		citations := make([]string, len(msg.Citations()))
		for j, c := range msg.Citations() {
			citations[j] = c.Value()
		}
		messageDTOs[i] = MessageDTO{
			ID:        msg.ID().Value(),
			Role:      msg.Role().Value(),
			Content:   msg.Content().Value(),
			Citations: citations,
			CreatedAt: msg.CreatedAt().String(),
		}
	}

	return shared.Ok[GetConversationResult, conversation.ConversationError](GetConversationResult{
		ID:        conv.ID().Value(),
		Title:     conv.Title().Value(),
		CreatedAt: conv.CreatedAt().String(),
		Messages:  messageDTOs,
	}), nil
}
