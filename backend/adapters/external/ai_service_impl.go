package external

import (
	"knowledge-base/application/conversation"
	"knowledge-base/domain/document"
)

type AIServiceImpl struct{}

func NewAIServiceImpl() *AIServiceImpl {
	return &AIServiceImpl{}
}

func (a *AIServiceImpl) GenerateResponse(query string, history []conversation.MessageHistory, documents []document.Document, modelName string) (conversation.AIResponse, error) {
	citationDocs := make([]string, 0)
	for i, doc := range documents {
		if i < 2 {
			citationDocs = append(citationDocs, doc.Name().Value())
		}
	}

	response := "根据您上传的资料，我为您整理了关于\"" + query + "\"的相关内容：\n\n" +
		"这是模拟的 AI 回答。在实际应用中，这里会调用真实的 AI 服务（如 OpenAI、Gemini 等）来生成回答。\n\n" +
		"回答会基于您上传的所有文档内容和历史对话记录，确保信息的准确性和相关性。"

	return conversation.AIResponse{
		Content:   response,
		Citations: citationDocs,
		UseModel:  modelName,
	}, nil
}

func (a *AIServiceImpl) ListModels() ([]string, error) {
	return []string{
		"deepseek-v3.2",
		"qwen3.5-122b-a10b",
		"qwen3-72b-chat",
		"qwen3-14b-chat",
		"qwen3-7b-chat",
	}, nil
}
