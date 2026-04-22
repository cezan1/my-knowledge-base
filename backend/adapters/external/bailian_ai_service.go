package external

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
	"time"

	"knowledge-base/application/conversation"
	"knowledge-base/domain/document"
)

type BailianAIService struct {
	apiKey    string
	modelName string
}

func NewBailianAIService(apiKey, accessKeyID, accessKeySecret, modelName string) *BailianAIService {
	return &BailianAIService{
		apiKey:    apiKey,
		modelName: modelName,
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

	effectiveModel := modelName
	if effectiveModel == "" {
		effectiveModel = s.modelName
	}

	// 使用OpenAI兼容格式，兼容模式端点
	response, err := s.tryCompatibleMode(prompt, history, effectiveModel)
	if err == nil {
		return response, nil
	}

	// 尝试使用DashScope原生格式
	response, err = s.tryDashScopeFormat(prompt, history, effectiveModel)
	if err == nil {
		return response, nil
	}

	return conversation.AIResponse{}, fmt.Errorf("无法连接到百炼API: %v", err)
}

func (s *BailianAIService) ListModels() ([]string, error) {
	models := []string{
		"deepseek-v3.2",
		"qwen3.5-122b-a10b",
		"qwen3-72b-chat",
		"qwen3-14b-chat",
		"qwen3-7b-chat",
	}
	return models, nil
}

func (s *BailianAIService) tryCompatibleMode(prompt string, history []conversation.MessageHistory, modelName string) (conversation.AIResponse, error) {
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

	return conversation.AIResponse{
		Content:   content,
		Citations: []string{},
		UseModel:  modelName,
	}, nil
}

func (s *BailianAIService) tryDashScopeFormat(prompt string, history []conversation.MessageHistory, modelName string) (conversation.AIResponse, error) {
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

	return conversation.AIResponse{
		Content:   content,
		Citations: []string{},
		UseModel:  modelName,
	}, nil
}
