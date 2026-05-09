package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"knowledge-base/application/conversation"
)

type AIController struct {
	aiService conversation.AIService
}

func NewAIController(aiService conversation.AIService) *AIController {
	return &AIController{
		aiService: aiService,
	}
}

func (c *AIController) ListModels(ctx *gin.Context) {
	models, err := c.aiService.ListModels()
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    models,
	})
}