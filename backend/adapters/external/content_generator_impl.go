package external

import (
	"knowledge-base/application/content"
	"knowledge-base/domain/document"
)

type ContentGeneratorImpl struct{}

func NewContentGeneratorImpl() *ContentGeneratorImpl {
	return &ContentGeneratorImpl{}
}

func (c *ContentGeneratorImpl) GenerateSummary(doc document.Document) (string, error) {
	content := doc.Content().Value()
	if len(content) > 200 {
		content = content[:200] + "..."
	}

	return "【文档摘要】《" + doc.Name().Value() + "》\n\n" +
		"本文档主要内容概述：\n" +
		"- 核心主题介绍\n" +
		"- 关键观点分析\n" +
		"- 重要数据和结论\n\n" +
		"原文预览：" + content, nil
}

func (c *ContentGeneratorImpl) GenerateMindMap(doc document.Document) (content.MindMapData, error) {
	return content.MindMapData{
		Title: doc.Name().Value(),
		Nodes: []content.MindMapNode{
			{
				ID:    "1",
				Label: "核心主题",
				Children: []content.MindMapNode{
					{ID: "1-1", Label: "子主题 A"},
					{ID: "1-2", Label: "子主题 B"},
				},
			},
			{
				ID:    "2",
				Label: "关键概念",
				Children: []content.MindMapNode{
					{ID: "2-1", Label: "概念 1"},
					{ID: "2-2", Label: "概念 2"},
					{ID: "2-3", Label: "概念 3"},
				},
			},
			{
				ID:    "3",
				Label: "相关资源",
				Children: []content.MindMapNode{
					{ID: "3-1", Label: "参考资料"},
				},
			},
		},
	}, nil
}
