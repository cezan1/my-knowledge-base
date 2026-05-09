package document

import (
	"fmt"
	"strings"
)

type RAGService struct {
	vectorStore     VectorStore
	embeddingService EmbeddingService
}

func NewRAGService(vectorStore VectorStore, embeddingService EmbeddingService) *RAGService {
	return &RAGService{
		vectorStore:     vectorStore,
		embeddingService: embeddingService,
	}
}

type RetrievalResult struct {
	ChunkID     string
	DocumentID  string
	Content     string
	Score       float64
	Document    *DocumentInfo
}

type DocumentInfo struct {
	ID       string
	Title    string
	FileName string
	Source   string
}

func (s *RAGService) Retrieve(query string, topK int, filters ...FilterOption) ([]RetrievalResult, error) {
	queryEmbedding, err := s.embeddingService.GenerateEmbedding(query)
	if err != nil {
		return nil, err
	}

	chunks, err := s.vectorStore.Search(query, topK)
	if err != nil {
		return nil, err
	}

	var results []RetrievalResult
	for _, chunk := range chunks {
		score := cosineSimilarity(queryEmbedding, chunk.Embedding)
		
		documentInfo, _ := s.getDocumentInfo(chunk.DocumentID)
		
		result := RetrievalResult{
			ChunkID:     chunk.ID,
			DocumentID:  chunk.DocumentID,
			Content:     chunk.Content,
			Score:       score,
			Document:    documentInfo,
		}
		
		results = append(results, result)
	}

	for i := 0; i < len(results)-1; i++ {
		for j := i + 1; j < len(results); j++ {
			if results[j].Score > results[i].Score {
				results[i], results[j] = results[j], results[i]
			}
		}
	}

	return results, nil
}

func (s *RAGService) getDocumentInfo(documentID string) (*DocumentInfo, error) {
	return &DocumentInfo{
		ID:       documentID,
		Title:    "Document",
		FileName: "unknown",
		Source:   "upload",
	}, nil
}

type FilterOption struct {
	Key    string
	Value  string
	Op     string
}

func (s *RAGService) RetrieveWithContext(query string, conversationHistory []string, topK int) ([]RetrievalResult, error) {
	enhancedQuery := s.enhanceQueryWithContext(query, conversationHistory)
	return s.Retrieve(enhancedQuery, topK)
}

func (s *RAGService) enhanceQueryWithContext(query string, conversationHistory []string) string {
	if len(conversationHistory) == 0 {
		return query
	}
	
	context := strings.Join(conversationHistory, "\n")
	return fmt.Sprintf("基于上下文：%s\n\n问题：%s", context, query)
}

func (s *RAGService) BuildPrompt(query string, results []RetrievalResult) string {
	if len(results) == 0 {
		return fmt.Sprintf("请回答以下问题：%s", query)
	}

	var contextBuilder strings.Builder
	contextBuilder.WriteString("参考文档内容：\n")
	contextBuilder.WriteString("========================================\n")

	for i, result := range results {
		sourceInfo := fmt.Sprintf("[文档来源: %s]", result.Document.FileName)
		if result.Document.Source != "" {
			sourceInfo += fmt.Sprintf(" (来源类型: %s)", result.Document.Source)
		}
		
		contextBuilder.WriteString(fmt.Sprintf("【片段%d】%s\n", i+1, sourceInfo))
		contextBuilder.WriteString(result.Content)
		contextBuilder.WriteString("\n----------------------------------------\n")
	}

	contextBuilder.WriteString("========================================\n")
	contextBuilder.WriteString(fmt.Sprintf("基于以上参考文档，请回答问题：%s\n", query))
	contextBuilder.WriteString("要求：\n")
	contextBuilder.WriteString("1. 优先使用参考文档中的信息进行回答\n")
	contextBuilder.WriteString("2. 如果文档中没有相关信息，请明确说明\n")
	contextBuilder.WriteString("3. 回答时请引用参考文档中的具体内容\n")
	contextBuilder.WriteString("4. 保持回答简洁明了\n")

	return contextBuilder.String()
}

func (s *RAGService) RetrieveAndBuildPrompt(query string, topK int, conversationHistory []string) (string, []RetrievalResult, error) {
	results, err := s.RetrieveWithContext(query, conversationHistory, topK)
	if err != nil {
		return "", nil, err
	}

	prompt := s.BuildPrompt(query, results)
	return prompt, results, nil
}

func (s *RAGService) ExtractCitations(answer string, results []RetrievalResult) []string {
	var citations []string
	for i, result := range results {
		if strings.Contains(answer, fmt.Sprintf("[%d]", i+1)) || 
		   strings.Contains(answer, fmt.Sprintf("片段%d", i+1)) {
			citations = append(citations, fmt.Sprintf("来源%d: %s", i+1, result.Document.FileName))
		}
	}
	return citations
}

func (s *RAGService) DeleteDocumentFromIndex(documentID string) error {
	return s.vectorStore.Delete(documentID)
}