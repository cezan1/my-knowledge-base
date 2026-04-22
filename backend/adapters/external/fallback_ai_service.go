package external

import (
	"knowledge-base/application/conversation"
	"knowledge-base/domain/document"
)

type FallbackAIService struct {
	primary  conversation.AIService
	fallback conversation.AIService
}

func NewFallbackAIService(primary, fallback conversation.AIService) *FallbackAIService {
	return &FallbackAIService{
		primary:  primary,
		fallback: fallback,
	}
}

func (s *FallbackAIService) GenerateResponse(query string, history []conversation.MessageHistory, documents []document.Document, modelName string) (conversation.AIResponse, error) {
	response, err := s.primary.GenerateResponse(query, history, documents, modelName)
	if err == nil {
		return response, nil
	}

	return s.fallback.GenerateResponse(query, history, documents, modelName)
}

func (s *FallbackAIService) ListModels() ([]string, error) {
	return s.primary.ListModels()
}
