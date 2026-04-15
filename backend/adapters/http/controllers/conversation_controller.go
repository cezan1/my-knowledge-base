package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"knowledge-base/application/conversation"
)

type ConversationController struct {
	createConversationUseCase *conversation.CreateConversationUseCase
	getConversationsUseCase   *conversation.GetConversationsUseCase
	getConversationUseCase    *conversation.GetConversationUseCase
	sendMessageUseCase        *conversation.SendMessageUseCase
}

func NewConversationController(
	createConversationUseCase *conversation.CreateConversationUseCase,
	getConversationsUseCase *conversation.GetConversationsUseCase,
	getConversationUseCase *conversation.GetConversationUseCase,
	sendMessageUseCase *conversation.SendMessageUseCase,
) *ConversationController {
	return &ConversationController{
		createConversationUseCase: createConversationUseCase,
		getConversationsUseCase:   getConversationsUseCase,
		getConversationUseCase:    getConversationUseCase,
		sendMessageUseCase:        sendMessageUseCase,
	}
}

func (c *ConversationController) Create(ctx *gin.Context) {
	userID := ctx.GetString("user_id")
	
	var req struct {
		Title string `json:"title" binding:"required"`
	}

	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	result, err := c.createConversationUseCase.Execute(conversation.CreateConversationCommand{
		UserID: userID,
		Title:  req.Title,
	})
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	if result.IsErr() {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": result.UnwrapErr().Error()})
		return
	}

	ctx.JSON(http.StatusCreated, result.Unwrap())
}

func (c *ConversationController) List(ctx *gin.Context) {
	userID := ctx.GetString("user_id")

	result, err := c.getConversationsUseCase.Execute(conversation.GetConversationsCommand{
		UserID: userID,
	})
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	if result.IsErr() {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": result.UnwrapErr().Error()})
		return
	}

	ctx.JSON(http.StatusOK, result.Unwrap())
}

func (c *ConversationController) Get(ctx *gin.Context) {
	var req struct {
		ConversationID string `json:"conversation_id" binding:"required"`
	}

	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	result, err := c.getConversationUseCase.Execute(conversation.GetConversationCommand{
		ConversationID: req.ConversationID,
	})
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	if result.IsErr() {
		ctx.JSON(http.StatusNotFound, gin.H{"error": result.UnwrapErr().Error()})
		return
	}

	ctx.JSON(http.StatusOK, result.Unwrap())
}

func (c *ConversationController) SendMessage(ctx *gin.Context) {
	userID := ctx.GetString("user_id")
	
	var req struct {
		ConversationID string `json:"conversation_id"`
		Content        string `json:"content" binding:"required"`
	}

	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	result, err := c.sendMessageUseCase.Execute(conversation.SendMessageCommand{
		UserID:         userID,
		ConversationID: req.ConversationID,
		Content:        req.Content,
	})
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	if result.IsErr() {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": result.UnwrapErr().Error()})
		return
	}

	ctx.JSON(http.StatusOK, result.Unwrap())
}
