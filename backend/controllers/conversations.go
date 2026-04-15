package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"knowledge-base/config"
	"knowledge-base/services"
)

type CreateConversationRequest struct {
	Title string `json:"title" binding:"required"`
}

type SendMessageRequest struct {
	Content string `json:"content" binding:"required"`
}

func CreateConversation(c *gin.Context) {
	userID := c.GetString("user_id")
	var req CreateConversationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	conversation := config.Conversation{
		UserID: userID,
		Title:  req.Title,
	}

	if err := config.DB.Create(&conversation).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create conversation"})
		return
	}

	c.JSON(http.StatusCreated, conversation)
}

func GetConversations(c *gin.Context) {
	userID := c.GetString("user_id")
	var conversations []config.Conversation
	if err := config.DB.Where("user_id = ?", userID).Order("created_at DESC").Find(&conversations).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, conversations)
}

func GetConversation(c *gin.Context) {
	userID := c.GetString("user_id")
	conversationID := c.Param("id")
	
	var conversation config.Conversation
	if err := config.DB.Where("id = ? AND user_id = ?", conversationID, userID).First(&conversation).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Conversation not found"})
		return
	}

	var messages []config.Message
	if err := config.DB.Where("conversation_id = ?", conversationID).Order("created_at ASC").Find(&messages).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"conversation": conversation, "messages": messages})
}

func SendMessage(c *gin.Context) {
	userID := c.GetString("user_id")
	conversationID := c.Param("id")
	
	var conversation config.Conversation
	if err := config.DB.Where("id = ? AND user_id = ?", conversationID, userID).First(&conversation).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Conversation not found"})
		return
	}

	var req SendMessageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userMessage := config.Message{
		ConversationID: conversationID,
		Role:           "user",
		Content:        req.Content,
	}
	config.DB.Create(&userMessage)

	response, citations := services.GetAIResponse(req.Content, userID)
	
	assistantMessage := config.Message{
		ConversationID: conversationID,
		Role:           "assistant",
		Content:        response,
		Citations:      citations,
	}
	config.DB.Create(&assistantMessage)

	c.JSON(http.StatusOK, gin.H{"user_message": userMessage, "assistant_message": assistantMessage})
}
