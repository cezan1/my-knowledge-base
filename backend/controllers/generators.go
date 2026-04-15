package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"knowledge-base/config"
	"knowledge-base/services"
)

func GenerateSummary(c *gin.Context) {
	userID := c.GetString("user_id")
	documentID := c.Param("id")
	
	var document config.Document
	if err := config.DB.Where("id = ? AND user_id = ?", documentID, userID).First(&document).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Document not found"})
		return
	}

	summary := services.GenerateSummary(document.Content, document.Name)
	c.JSON(http.StatusOK, gin.H{"summary": summary})
}

func GenerateMindMap(c *gin.Context) {
	userID := c.GetString("user_id")
	documentID := c.Param("id")
	
	var document config.Document
	if err := config.DB.Where("id = ? AND user_id = ?", documentID, userID).First(&document).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Document not found"})
		return
	}

	mindMap := services.GenerateMindMap(document.Content, document.Name)
	c.JSON(http.StatusOK, gin.H{"mindmap": mindMap})
}
