package conversation

import (
	"knowledge-base/application/document"
	"knowledge-base/domain/conversation"
	"knowledge-base/domain/shared"
	"knowledge-base/domain/user"
)

type SendMessageCommand struct {
	UserID          string
	ConversationID  string
	Content         string
}

type SendMessageResult struct {
	ConversationID      string
	UserMessageID       string
	AssistantMessageID  string
	AssistantContent    string
}

type SendMessageUseCase struct {
	conversationRepository ConversationRepository
	messageRepository      MessageRepository
	aiService             AIService
	documentRepository    document.DocumentRepository
}

func NewSendMessageUseCase(conversationRepository ConversationRepository, 
	messageRepository MessageRepository, aiService AIService, 
	documentRepository document.DocumentRepository) *SendMessageUseCase {
	return &SendMessageUseCase{
		conversationRepository: conversationRepository,
		messageRepository:      messageRepository,
		aiService:             aiService,
		documentRepository:    documentRepository,
	}
}

func (uc *SendMessageUseCase) Execute(cmd SendMessageCommand) (shared.Result[SendMessageResult, conversation.ConversationError], error) {
	var conv *conversation.Conversation
	var err error

	if cmd.ConversationID != "" {
		conv, err = uc.conversationRepository.FindByID(conversation.ConversationIdFromValue(cmd.ConversationID))
		if err != nil {
			return shared.Err[SendMessageResult, conversation.ConversationError](&conversation.ConversationNotFoundError{}), err
		}
		if conv == nil {
			return shared.Err[SendMessageResult, conversation.ConversationError](&conversation.ConversationNotFoundError{ConversationID: conversation.ConversationIdFromValue(cmd.ConversationID)}), nil
		}
	} else {
		title, _ := conversation.ConversationTitleFromValue("新对话")
		newConv := conversation.ConversationCreate(
			user.UserIdFromValue(cmd.UserID),
			title,
			"",
		)
		err = uc.conversationRepository.Save(newConv)
		if err != nil {
			return shared.Err[SendMessageResult, conversation.ConversationError](&conversation.ConversationNotFoundError{}), err
		}
		conv = &newConv
	}

	userContent, err := conversation.MessageContentFromValue(cmd.Content)
	if err != nil {
		return shared.Err[SendMessageResult, conversation.ConversationError](&conversation.ConversationNotFoundError{}), err
	}

	userMessage := conv.AddMessage(conversation.MessageRoleUser, userContent, []conversation.Citation{}, "")
	err = uc.messageRepository.Save(userMessage)
	if err != nil {
		return shared.Err[SendMessageResult, conversation.ConversationError](&conversation.ConversationNotFoundError{}), err
	}

	docs, err := uc.documentRepository.FindByUserID(user.UserIdFromValue(cmd.UserID))
	if err != nil {
		return shared.Err[SendMessageResult, conversation.ConversationError](&conversation.ConversationNotFoundError{}), err
	}

	history, err := uc.messageRepository.FindByConversationID(conv.ID())
	if err != nil {
		return shared.Err[SendMessageResult, conversation.ConversationError](&conversation.ConversationNotFoundError{}), err
	}

	var messageHistory []MessageHistory
	for _, msg := range history {
		messageHistory = append(messageHistory, MessageHistory{
			Role:    msg.Role().Value(),
			Content: msg.Content().Value(),
		})
	}

	aiResponse, err := uc.aiService.GenerateResponse(cmd.Content, messageHistory, docs, conv.ModelName())
	if err != nil {
		return shared.Err[SendMessageResult, conversation.ConversationError](&conversation.ConversationNotFoundError{}), err
	}

	assistantContent, _ := conversation.MessageContentFromValue(aiResponse.Content)
	citations := conversation.CitationsFromValues(aiResponse.Citations)
	assistantMessage := conv.AddMessage(conversation.MessageRoleAssistant, assistantContent, citations, aiResponse.UseModel)
	err = uc.messageRepository.Save(assistantMessage)
	if err != nil {
		return shared.Err[SendMessageResult, conversation.ConversationError](&conversation.ConversationNotFoundError{}), err
	}

	return shared.Ok[SendMessageResult, conversation.ConversationError](SendMessageResult{
		ConversationID:      conv.ID().Value(),
		UserMessageID:       userMessage.ID().Value(),
		AssistantMessageID:  assistantMessage.ID().Value(),
		AssistantContent:    assistantMessage.Content().Value(),
	}), nil
}
