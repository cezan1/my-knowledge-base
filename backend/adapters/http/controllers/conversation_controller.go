package controllers

import (
	"fmt"
	"net/http"
	"time"

	"knowledge-base/application/conversation"

	"github.com/gin-gonic/gin"
)

type ConversationController struct {
	createConversationUseCase      *conversation.CreateConversationUseCase
	getConversationsUseCase        *conversation.GetConversationsUseCase
	getConversationUseCase         *conversation.GetConversationUseCase
	sendMessageUseCase             *conversation.SendMessageUseCase
	deleteConversationUseCase      *conversation.DeleteConversationUseCase
	updateConversationTitleUseCase *conversation.UpdateConversationTitleUseCase
}

func NewConversationController(
	createConversationUseCase *conversation.CreateConversationUseCase,
	getConversationsUseCase *conversation.GetConversationsUseCase,
	getConversationUseCase *conversation.GetConversationUseCase,
	sendMessageUseCase *conversation.SendMessageUseCase,
	deleteConversationUseCase *conversation.DeleteConversationUseCase,
	updateConversationTitleUseCase *conversation.UpdateConversationTitleUseCase,
) *ConversationController {
	return &ConversationController{
		createConversationUseCase:      createConversationUseCase,
		getConversationsUseCase:        getConversationsUseCase,
		getConversationUseCase:         getConversationUseCase,
		sendMessageUseCase:             sendMessageUseCase,
		deleteConversationUseCase:      deleteConversationUseCase,
		updateConversationTitleUseCase: updateConversationTitleUseCase,
	}
}

func (c *ConversationController) Create(ctx *gin.Context) {
	userID := ctx.GetString("user_id")

	var req struct {
		Title     string `json:"title" binding:"required"`
		ModelName string `json:"modelName"`
	}

	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"success": false, "error": err.Error()})
		return
	}

	fmt.Printf("DEBUG: Create conversation - UserID: %s, Title: %s, ModelName: %s\n", userID, req.Title, req.ModelName)

	result, err := c.createConversationUseCase.Execute(conversation.CreateConversationCommand{
		UserID:    userID,
		Title:     req.Title,
		ModelName: req.ModelName,
	})
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": err.Error()})
		return
	}

	if result.IsErr() {
		ctx.JSON(http.StatusBadRequest, gin.H{"success": false, "error": result.UnwrapErr().Error()})
		return
	}

	data := result.Unwrap()
	ctx.JSON(http.StatusCreated, gin.H{
		"success": true,
		"data": gin.H{
			"id":        data.ConversationID,
			"title":     data.Title,
			"modelName": data.ModelName,
			"messages":  []interface{}{},
			"createdAt": time.Now().Format(time.RFC3339),
		},
	})
}

func (c *ConversationController) List(ctx *gin.Context) {
	userID := ctx.GetString("user_id")
	fmt.Printf("DEBUG: List conversations - UserID: %s\n", userID)

	result, err := c.getConversationsUseCase.Execute(conversation.GetConversationsCommand{
		UserID: userID,
	})
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": err.Error()})
		return
	}

	if result.IsErr() {
		ctx.JSON(http.StatusBadRequest, gin.H{"success": false, "error": result.UnwrapErr().Error()})
		return
	}

	data := result.Unwrap()
	ctx.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    data.Conversations,
	})
}

func (c *ConversationController) Get(ctx *gin.Context) {
	var req struct {
		ConversationID string `json:"conversation_id" binding:"required"`
	}

	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"success": false, "error": err.Error()})
		return
	}

	result, err := c.getConversationUseCase.Execute(conversation.GetConversationCommand{
		ConversationID: req.ConversationID,
	})
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": err.Error()})
		return
	}

	if result.IsErr() {
		ctx.JSON(http.StatusNotFound, gin.H{"success": false, "error": result.UnwrapErr().Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    result.Unwrap(),
	})
}

func (c *ConversationController) SendMessage(ctx *gin.Context) {
	userID := ctx.GetString("user_id")

	var req struct {
		ConversationID string   `json:"conversation_id"`
		Content        string   `json:"content" binding:"required"`
		DocumentIDs    []string `json:"document_ids"`
	}

	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"success": false, "error": err.Error()})
		return
	}

	result, err := c.sendMessageUseCase.Execute(conversation.SendMessageCommand{
		UserID:         userID,
		ConversationID: req.ConversationID,
		Content:        req.Content,
		DocumentIDs:    req.DocumentIDs,
	})
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": err.Error()})
		return
	}

	if result.IsErr() {
		ctx.JSON(http.StatusBadRequest, gin.H{"success": false, "error": result.UnwrapErr().Error()})
		return
	}

	data := result.Unwrap()
	ctx.JSON(http.StatusOK, gin.H{
		"success": true,
		"data": gin.H{
			"conversationId":     data.ConversationID,
			"userMessageId":      data.UserMessageID,
			"assistantMessageId": data.AssistantMessageID,
			"assistantContent":   data.AssistantContent,
			"citations":          data.Citations,
		},
	})
}

func (c *ConversationController) Delete(ctx *gin.Context) {
	var req struct {
		ConversationID string `json:"conversation_id" binding:"required"`
	}

	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"success": false, "error": err.Error()})
		return
	}

	result, err := c.deleteConversationUseCase.Execute(conversation.DeleteConversationCommand{
		ConversationID: req.ConversationID,
	})
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": err.Error()})
		return
	}

	if result.IsErr() {
		ctx.JSON(http.StatusNotFound, gin.H{"success": false, "error": result.UnwrapErr().Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"success": true, "data": nil})
}

func (c *ConversationController) UpdateTitle(ctx *gin.Context) {
	var req struct {
		ConversationID string `json:"conversation_id" binding:"required"`
		Title          string `json:"title" binding:"required"`
	}

	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"success": false, "error": err.Error()})
		return
	}

	result, err := c.updateConversationTitleUseCase.Execute(conversation.UpdateConversationTitleCommand{
		ConversationID: req.ConversationID,
		Title:          req.Title,
	})
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": err.Error()})
		return
	}

	if result.IsErr() {
		ctx.JSON(http.StatusNotFound, gin.H{"success": false, "error": result.UnwrapErr().Error()})
		return
	}

	data := result.Unwrap()
	ctx.JSON(http.StatusOK, gin.H{
		"success": true,
		"data": gin.H{
			"conversationId": data.ConversationID,
			"title":          data.Title,
		},
	})
}
