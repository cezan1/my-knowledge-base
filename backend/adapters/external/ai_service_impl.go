package external

import (
	"encoding/json"
	"fmt"

	"knowledge-base/application/conversation"
	"knowledge-base/domain/document"
	"knowledge-base/domain/configuration"
)

type AIServiceImpl struct {
	configRepo configuration.ConfigurationRepository
}

func NewAIServiceImpl(configRepo configuration.ConfigurationRepository) *AIServiceImpl {
	return &AIServiceImpl{
		configRepo: configRepo,
	}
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
	if a.configRepo == nil {
		return []string{}, fmt.Errorf("配置仓库未初始化")
	}
	
	config, err := a.configRepo.Get("ai_models")
	if err != nil || config == nil {
		return []string{}, fmt.Errorf("无法获取模型配置，请确认数据库配置")
	}
	
	var models []string
	if err := json.Unmarshal([]byte(config.Value()), &models); err != nil {
		return []string{}, fmt.Errorf("模型配置格式错误")
	}
	
	if len(models) == 0 {
		return []string{}, fmt.Errorf("未配置任何模型，请确认数据库配置")
	}
	
	return models, nil
}
