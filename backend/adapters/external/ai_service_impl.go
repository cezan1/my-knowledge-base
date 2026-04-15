package external

import (
	"knowledge-base/application/conversation"
	"knowledge-base/domain/document"
)

type AIServiceImpl struct{}

func NewAIServiceImpl() *AIServiceImpl {
	return &AIServiceImpl{}
}

func (a *AIServiceImpl) GenerateResponse(query string, documents []document.Document) (conversation.AIResponse, error) {
	citationDocs := make([]string, 0)
	for i, doc := range documents {
		if i < 2 {
			citationDocs = append(citationDocs, doc.Name().Value())
		}
	}

	response := "根据您上传的资料，我为您整理了关于\"" + query + "\"的相关内容：\n\n" +
		"这是模拟的 AI 回答。在实际应用中，这里会调用真实的 AI 服务（如 OpenAI、Gemini 等）来生成回答。\n\n" +
		"回答会基于您上传的所有文档内容，确保信息的准确性和相关性。"

	return conversation.AIResponse{
		Content:   response,
		Citations: citationDocs,
	}, nil
}
