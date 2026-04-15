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
	ID        string
	Title     string
	CreatedAt string
	MessageCount int
}

type GetConversationsUseCase struct {
	conversationRepository ConversationRepository
}

func NewGetConversationsUseCase(conversationRepository ConversationRepository) *GetConversationsUseCase {
	return &GetConversationsUseCase{
		conversationRepository: conversationRepository,
	}
}

func (uc *GetConversationsUseCase) Execute(cmd GetConversationsCommand) (shared.Result[GetConversationsResult, conversation.ConversationError], error) {
	convs, err := uc.conversationRepository.FindByUserID(user.UserIdFromValue(cmd.UserID))
	if err != nil {
		return shared.Err[GetConversationsResult, conversation.ConversationError](&conversation.ConversationNotFoundError{}), err
	}

	dtoList := make([]ConversationDTO, len(convs))
	for i, conv := range convs {
		dtoList[i] = ConversationDTO{
			ID:            conv.ID().Value(),
			Title:         conv.Title().Value(),
			CreatedAt:     conv.CreatedAt().String(),
			MessageCount:  len(conv.Messages()),
		}
	}

	return shared.Ok[GetConversationsResult, conversation.ConversationError](GetConversationsResult{
		Conversations: dtoList,
	}), nil
}
