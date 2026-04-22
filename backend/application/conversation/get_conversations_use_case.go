package conversation

import (
	"knowledge-base/domain/conversation"
	"knowledge-base/domain/shared"
	"knowledge-base/domain/user"
)

type GetConversationsCommand struct {
	UserID string
}

type GetConversationsResult struct {
	Conversations []ConversationDTO
}

type ConversationDTO struct {
	ID        string        `json:"id"`
	Title     string        `json:"title"`
	ModelName string        `json:"modelName"`
	CreatedAt string        `json:"createdAt"`
	Messages  []MessageDTO  `json:"messages"`
}

type GetConversationsUseCase struct {
	conversationRepository ConversationRepository
	messageRepository      MessageRepository
}

func NewGetConversationsUseCase(conversationRepository ConversationRepository, messageRepository MessageRepository) *GetConversationsUseCase {
	return &GetConversationsUseCase{
		conversationRepository: conversationRepository,
		messageRepository:      messageRepository,
	}
}

func (uc *GetConversationsUseCase) Execute(cmd GetConversationsCommand) (shared.Result[GetConversationsResult, conversation.ConversationError], error) {
	convs, err := uc.conversationRepository.FindByUserID(user.UserIdFromValue(cmd.UserID))
	if err != nil {
		return shared.Err[GetConversationsResult, conversation.ConversationError](&conversation.ConversationNotFoundError{}), err
	}

	dtoList := make([]ConversationDTO, len(convs))
	for i, conv := range convs {
		messages, err := uc.messageRepository.FindByConversationID(conv.ID())
		if err != nil {
			return shared.Err[GetConversationsResult, conversation.ConversationError](&conversation.ConversationNotFoundError{}), err
		}

		messageDTOs := make([]MessageDTO, len(messages))
		for j, msg := range messages {
			citations := make([]string, len(msg.Citations()))
			for k, c := range msg.Citations() {
				citations[k] = c.Value()
			}
			messageDTOs[j] = MessageDTO{
				ID:        msg.ID().Value(),
				Role:      msg.Role().Value(),
				Content:   msg.Content().Value(),
				Citations: citations,
				CreatedAt: msg.CreatedAt().String(),
			}
		}

		dtoList[i] = ConversationDTO{
			ID:        conv.ID().Value(),
			Title:     conv.Title().Value(),
			ModelName: conv.ModelName(),
			CreatedAt: conv.CreatedAt().String(),
			Messages:  messageDTOs,
		}
	}

	return shared.Ok[GetConversationsResult, conversation.ConversationError](GetConversationsResult{
		Conversations: dtoList,
	}), nil
}
