package controllers

import (
	"knowledge-base/application/document"
	"net/http"

	"github.com/gin-gonic/gin"
)

type RAGController struct {
	ragService *document.RAGService
}

func NewRAGController(ragService *document.RAGService) *RAGController {
	return &RAGController{
		ragService: ragService,
	}
}

type RetrieveRequest struct {
	Query       string   `json:"query" binding:"required"`
	TopK        int      `json:"top_k"`
	ConversationHistory []string `json:"conversation_history"`
}

type RetrieveResponse struct {
	Results []struct {
		ChunkID     string               `json:"chunk_id"`
		DocumentID  string               `json:"document_id"`
		Content     string               `json:"content"`
		Score       float64              `json:"score"`
		Document    *document.DocumentInfo `json:"document"`
	} `json:"results"`
}

func (c *RAGController) Retrieve(ctx *gin.Context) {
	var req RetrieveRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if req.TopK <= 0 {
		req.TopK = 5
	}

	results, err := c.ragService.RetrieveWithContext(req.Query, req.ConversationHistory, req.TopK)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	var response RetrieveResponse
	for _, result := range results {
		response.Results = append(response.Results, struct {
			ChunkID     string               `json:"chunk_id"`
			DocumentID  string               `json:"document_id"`
			Content     string               `json:"content"`
			Score       float64              `json:"score"`
			Document    *document.DocumentInfo `json:"document"`
		}{
			ChunkID:    result.ChunkID,
			DocumentID: result.DocumentID,
			Content:    result.Content,
			Score:      result.Score,
			Document:   result.Document,
		})
	}

	ctx.JSON(http.StatusOK, response)
}

type QueryRequest struct {
	Query       string   `json:"query" binding:"required"`
	TopK        int      `json:"top_k"`
	ConversationHistory []string `json:"conversation_history"`
}

type QueryResponse struct {
	Prompt      string               `json:"prompt"`
	References  []document.RetrievalResult `json:"references"`
}

func (c *RAGController) Query(ctx *gin.Context) {
	var req QueryRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if req.TopK <= 0 {
		req.TopK = 5
	}

	prompt, references, err := c.ragService.RetrieveAndBuildPrompt(req.Query, req.TopK, req.ConversationHistory)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, QueryResponse{
		Prompt:     prompt,
		References: references,
	})
}

func (c *RAGController) DeleteFromIndex(ctx *gin.Context) {
	var req struct {
		DocumentID string `json:"document_id" binding:"required"`
	}
	
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	
	if err := c.ragService.DeleteDocumentFromIndex(req.DocumentID); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Document removed from index successfully"})
}