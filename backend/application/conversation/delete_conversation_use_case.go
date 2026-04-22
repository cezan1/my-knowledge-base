package conversation

import (
	"knowledge-base/domain/conversation"
	"knowledge-base/domain/shared"
)

type DeleteConversationCommand struct {
	ConversationID string
}

type DeleteConversationResult struct {
	Success bool
}

type DeleteConversationUseCase struct {
	conversationRepository ConversationRepository
	messageRepository      MessageRepository
}

func NewDeleteConversationUseCase(
	conversationRepository ConversationRepository,
	messageRepository MessageRepository,
) *DeleteConversationUseCase {
	return &DeleteConversationUseCase{
		conversationRepository: conversationRepository,
		messageRepository:      messageRepository,
	}
}

func (uc *DeleteConversationUseCase) Execute(cmd DeleteConversationCommand) (shared.Result[DeleteConversationResult, conversation.ConversationError], error) {
	convID := conversation.ConversationIdFromValue(cmd.ConversationID)
	
	err := uc.messageRepository.DeleteByConversationID(convID)
	if err != nil {
		return shared.Err[DeleteConversationResult, conversation.ConversationError](&conversation.ConversationNotFoundError{}), err
	}

	err = uc.conversationRepository.Delete(convID)
	if err != nil {
		return shared.Err[DeleteConversationResult, conversation.ConversationError](&conversation.ConversationNotFoundError{}), err
	}

	return shared.Ok[DeleteConversationResult, conversation.ConversationError](DeleteConversationResult{
		Success: true,
	}), nil
}