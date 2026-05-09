package external

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
	"time"

	"knowledge-base/application/conversation"
	"knowledge-base/domain/configuration"
	"knowledge-base/domain/document"
)

type BailianAIService struct {
	apiKey     string
	modelName  string
	configRepo configuration.ConfigurationRepository
}

func NewBailianAIService(apiKey, accessKeyID, accessKeySecret, modelName string, configRepo configuration.ConfigurationRepository) *BailianAIService {
	return &BailianAIService{
		apiKey:     apiKey,
		modelName:  modelName,
		configRepo: configRepo,
	}
}

func (s *BailianAIService) GenerateResponse(query string, history []conversation.MessageHistory, documents []document.Document, modelName string) (conversation.AIResponse, error) {
	var context string
	for _, doc := range documents {
		context += doc.Name().Value() + ":\n" + doc.Content().Value() + "\n\n"
	}

	if context == "" {
		context = "用户没有上传文档，直接回答问题。"
	}

	prompt := fmt.Sprintf(`
基于以下文档内容，回答用户的问题。

文档内容：
%s

用户问题：%s

请提供详细的回答，并在回答末尾列出引用的来源文档名称。
`, context, query)

	if modelName == "" {
		return conversation.AIResponse{}, fmt.Errorf("必须指定模型名称")
	}

	if s.configRepo != nil {
		models, err := s.ListModels()
		if err != nil {
			return conversation.AIResponse{}, fmt.Errorf("无法获取模型配置，请确认数据库配置")
		}

		isValidModel := false
		for _, m := range models {
			if m == modelName {
				isValidModel = true
				break
			}
		}

		if !isValidModel {
			return conversation.AIResponse{}, fmt.Errorf("模型 %s 不在配置列表中，请使用配置的模型", modelName)
		}
	}

	fmt.Printf("[DEBUG] BailianAIService - 调用百炼API, 模型: %s, API Key: %s, 文档数量: %d\n", modelName, s.apiKey[:8]+"...", len(documents))

	// 使用OpenAI兼容格式，兼容模式端点
	response, err := s.tryCompatibleMode(prompt, history, modelName, documents)
	if err == nil {
		fmt.Printf("[DEBUG] BailianAIService - 百炼API调用成功, 模型: %s\n", modelName)
		return response, nil
	}

	fmt.Printf("[DEBUG] BailianAIService - 兼容模式失败: %v\n", err)

	// 尝试使用DashScope原生格式
	response, err = s.tryDashScopeFormat(prompt, history, modelName, documents)
	if err == nil {
		fmt.Printf("[DEBUG] BailianAIService - DashScope格式调用成功, 模型: %s\n", modelName)
		return response, nil
	}

	fmt.Printf("[DEBUG] BailianAIService - 所有模式都失败: %v\n", err)
	return conversation.AIResponse{}, fmt.Errorf("无法连接到百炼API: %v", err)
}

func (s *BailianAIService) ListModels() ([]string, error) {
	if s.configRepo == nil {
		return []string{}, fmt.Errorf("配置仓库未初始化")
	}

	config, err := s.configRepo.Get("ai_models")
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

func (s *BailianAIService) tryCompatibleMode(prompt string, history []conversation.MessageHistory, modelName string, documents []document.Document) (conversation.AIResponse, error) {
	messages := []map[string]interface{}{}

	for _, h := range history {
		messages = append(messages, map[string]interface{}{
			"role":    h.Role,
			"content": h.Content,
		})
	}

	messages = append(messages, map[string]interface{}{
		"role":    "user",
		"content": prompt,
	})

	requestBody := map[string]interface{}{
		"model":       modelName,
		"messages":    messages,
		"max_tokens":  2048,
		"temperature": 0.7,
		"stream":      false,
	}

	jsonBody, err := json.Marshal(requestBody)
	if err != nil {
		return conversation.AIResponse{}, err
	}

	req, err := http.NewRequest("POST", "https://dashscope.aliyuncs.com/compatible-mode/v1/chat/completions", bytes.NewBuffer(jsonBody))
	if err != nil {
		return conversation.AIResponse{}, err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+s.apiKey)

	client := &http.Client{Timeout: 60 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return conversation.AIResponse{}, err
	}
	defer resp.Body.Close()

	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return conversation.AIResponse{}, err
	}

	if resp.StatusCode != http.StatusOK {
		return conversation.AIResponse{}, fmt.Errorf("API返回错误状态码: %d, 响应: %s", resp.StatusCode, string(body))
	}

	var result map[string]interface{}
	if err := json.Unmarshal(body, &result); err != nil {
		return conversation.AIResponse{}, err
	}

	choices, ok := result["choices"].([]interface{})
	if !ok || len(choices) == 0 {
		return conversation.AIResponse{}, fmt.Errorf("没有返回结果")
	}

	firstChoice, ok := choices[0].(map[string]interface{})
	if !ok {
		return conversation.AIResponse{}, fmt.Errorf("结果格式错误")
	}

	message, ok := firstChoice["message"].(map[string]interface{})
	if !ok {
		return conversation.AIResponse{}, fmt.Errorf("消息格式错误")
	}

	content, ok := message["content"].(string)
	if !ok {
		return conversation.AIResponse{}, fmt.Errorf("内容为空")
	}

	var citations []string
	for _, doc := range documents {
		citations = append(citations, doc.Name().Value())
	}

	return conversation.AIResponse{
		Content:   content,
		Citations: citations,
		UseModel:  modelName,
	}, nil
}

func (s *BailianAIService) tryDashScopeFormat(prompt string, history []conversation.MessageHistory, modelName string, documents []document.Document) (conversation.AIResponse, error) {
	messages := []map[string]interface{}{}

	for _, h := range history {
		messages = append(messages, map[string]interface{}{
			"role":    h.Role,
			"content": h.Content,
		})
	}

	messages = append(messages, map[string]interface{}{
		"role":    "user",
		"content": prompt,
	})

	requestBody := map[string]interface{}{
		"model": modelName,
		"input": map[string]interface{}{
			"messages": messages,
		},
		"parameters": map[string]interface{}{
			"max_tokens":  2048,
			"temperature": 0.7,
		},
	}

	jsonBody, err := json.Marshal(requestBody)
	if err != nil {
		return conversation.AIResponse{}, err
	}

	req, err := http.NewRequest("POST", "https://dashscope.aliyuncs.com/api/text/chat", bytes.NewBuffer(jsonBody))
	if err != nil {
		return conversation.AIResponse{}, err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-DashScope-APIKey", s.apiKey)

	client := &http.Client{Timeout: 60 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return conversation.AIResponse{}, err
	}
	defer resp.Body.Close()

	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return conversation.AIResponse{}, err
	}

	if resp.StatusCode != http.StatusOK {
		return conversation.AIResponse{}, fmt.Errorf("API返回错误状态码: %d", resp.StatusCode)
	}

	var result map[string]interface{}
	if err := json.Unmarshal(body, &result); err != nil {
		return conversation.AIResponse{}, err
	}

	output, ok := result["output"].(map[string]interface{})
	if !ok {
		return conversation.AIResponse{}, fmt.Errorf("响应格式错误")
	}

	choices, ok := output["choices"].([]interface{})
	if !ok || len(choices) == 0 {
		return conversation.AIResponse{}, fmt.Errorf("没有返回结果")
	}

	firstChoice, ok := choices[0].(map[string]interface{})
	if !ok {
		return conversation.AIResponse{}, fmt.Errorf("结果格式错误")
	}

	message, ok := firstChoice["message"].(map[string]interface{})
	if !ok {
		return conversation.AIResponse{}, fmt.Errorf("消息格式错误")
	}

	content, ok := message["content"].(string)
	if !ok {
		return conversation.AIResponse{}, fmt.Errorf("内容为空")
	}

	var citations []string
	for _, doc := range documents {
		citations = append(citations, doc.Name().Value())
	}

	return conversation.AIResponse{
		Content:   content,
		Citations: citations,
		UseModel:  modelName,
	}, nil
}
