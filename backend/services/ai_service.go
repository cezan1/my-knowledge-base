package services

import (
	"encoding/json"
	"knowledge-base/config"
)

func GetAIResponse(query string, userID string) (string, string) {
	var documents []config.Document
	config.DB.Where("user_id = ?", userID).Find(&documents)

	citationDocs := make([]string, 0)
	for i, doc := range documents {
		if i < 2 {
			citationDocs = append(citationDocs, doc.Name)
		}
	}

	citationsJSON, _ := json.Marshal(citationDocs)

	response := "根据您上传的资料，我为您整理了关于\"" + query + "\"的相关内容：\n\n" +
		"这是模拟的 AI 回答。在实际应用中，这里会调用真实的 AI 服务（如 OpenAI、Gemini 等）来生成回答。\n\n" +
		"回答会基于您上传的所有文档内容，确保信息的准确性和相关性。"

	return response, string(citationsJSON)
}

func GenerateSummary(content string, documentName string) string {
	if len(content) > 200 {
		content = content[:200] + "..."
	}
	
	return "【文档摘要】《" + documentName + "》\n\n" +
		"本文档主要内容概述：\n" +
		"- 核心主题介绍\n" +
		"- 关键观点分析\n" +
		"- 重要数据和结论\n\n" +
		"原文预览：" + content
}

func GenerateMindMap(content string, documentName string) map[string]interface{} {
	return map[string]interface{}{
		"title": documentName,
		"nodes": []map[string]interface{}{
			{
				"id":    "1",
				"label": "核心主题",
				"children": []map[string]interface{}{
					{"id": "1-1", "label": "子主题 A"},
					{"id": "1-2", "label": "子主题 B"},
				},
			},
			{
				"id":    "2",
				"label": "关键概念",
				"children": []map[string]interface{}{
					{"id": "2-1", "label": "概念 1"},
					{"id": "2-2", "label": "概念 2"},
					{"id": "2-3", "label": "概念 3"},
				},
			},
			{
				"id":    "3",
				"label": "相关资源",
				"children": []map[string]interface{}{
					{"id": "3-1", "label": "参考资料"},
				},
			},
		},
	}
}
