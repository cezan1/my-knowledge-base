package conversation

import (
	"knowledge-base/domain/conversation"
	"knowledge-base/domain/shared"
)

type UpdateConversationTitleCommand struct {
	ConversationID string
	Title          string
}

type UpdateConversationTitleResult struct {
	ConversationID string
	Title          string
}

type UpdateConversationTitleUseCase struct {
	conversationRepository ConversationRepository
}

func NewUpdateConversationTitleUseCase(conversationRepository ConversationRepository) *UpdateConversationTitleUseCase {
	return &UpdateConversationTitleUseCase{
		conversationRepository: conversationRepository,
	}
}

func (uc *UpdateConversationTitleUseCase) Execute(cmd UpdateConversationTitleCommand) (shared.Result[UpdateConversationTitleResult, conversation.ConversationError], error) {
	convId := conversation.ConversationIdFromValue(cmd.ConversationID)
	
	conv, err := uc.conversationRepository.FindByID(convId)
	if err != nil {
		return shared.Err[UpdateConversationTitleResult, conversation.ConversationError](&conversation.ConversationNotFoundError{}), err
	}

	if conv == nil {
		return shared.Err[UpdateConversationTitleResult, conversation.ConversationError](&conversation.ConversationNotFoundError{}), nil
	}

	title, err := conversation.ConversationTitleFromValue(cmd.Title)
	if err != nil {
		return shared.Err[UpdateConversationTitleResult, conversation.ConversationError](&conversation.ConversationTitleInvalidError{}), err
	}

	err = uc.conversationRepository.UpdateTitle(convId, title.Value())
	if err != nil {
		return shared.Err[UpdateConversationTitleResult, conversation.ConversationError](&conversation.ConversationNotFoundError{}), err
	}

	return shared.Ok[UpdateConversationTitleResult, conversation.ConversationError](UpdateConversationTitleResult{
		ConversationID: conv.ID().Value(),
		Title:          title.Value(),
	}), nil
}