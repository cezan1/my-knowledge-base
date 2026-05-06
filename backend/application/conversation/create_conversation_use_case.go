package conversation

import (
	"knowledge-base/domain/conversation"
	"knowledge-base/domain/shared"
	"knowledge-base/domain/user"
)

type CreateConversationCommand struct {
	UserID    string
	Title     string
	ModelName string
}

type CreateConversationResult struct {
	ConversationID string
	Title          string
	ModelName      string
}

type CreateConversationUseCase struct {
	conversationRepository ConversationRepository
}

func NewCreateConversationUseCase(conversationRepository ConversationRepository) *CreateConversationUseCase {
	return &CreateConversationUseCase{
		conversationRepository: conversationRepository,
	}
}

func (uc *CreateConversationUseCase) Execute(cmd CreateConversationCommand) (shared.Result[CreateConversationResult, conversation.ConversationError], error) {
	title, err := conversation.ConversationTitleFromValue(cmd.Title)
	if err != nil {
		return shared.Err[CreateConversationResult, conversation.ConversationError](&conversation.ConversationNotFoundError{}), err
	}

	newConversation := conversation.ConversationCreate(
		user.UserIdFromValue(cmd.UserID),
		title,
		cmd.ModelName,
	)

	err = uc.conversationRepository.Save(newConversation)
	if err != nil {
		return shared.Err[CreateConversationResult, conversation.ConversationError](&conversation.ConversationNotFoundError{}), err
	}

	return shared.Ok[CreateConversationResult, conversation.ConversationError](CreateConversationResult{
		ConversationID: newConversation.ID().Value(),
		Title:          newConversation.Title().Value(),
		ModelName:      newConversation.ModelName(),
	}), nil
}
