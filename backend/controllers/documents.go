package controllers

import (
	"io"
	"net/http"
	"os"
	"path/filepath"

	"github.com/gin-gonic/gin"
	"knowledge-base/config"
)

func GetDocuments(c *gin.Context) {
	userID := c.GetString("user_id")
	var documents []config.Document
	if err := config.DB.Where("user_id = ?", userID).Find(&documents).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, documents)
}

func GetDocument(c *gin.Context) {
	userID := c.GetString("user_id")
	documentID := c.Param("id")
	
	var document config.Document
	if err := config.DB.Where("id = ? AND user_id = ?", documentID, userID).First(&document).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Document not found"})
		return
	}
	c.JSON(http.StatusOK, document)
}

func UploadDocument(c *gin.Context) {
	userID := c.GetString("user_id")
	
	file, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "File is required"})
		return
	}

	fileType := filepath.Ext(file.Filename)[1:]
	if !isValidFileType(fileType) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Unsupported file type"})
		return
	}

	uploadDir := "./uploads"
	if err := os.MkdirAll(uploadDir, os.ModePerm); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create upload directory"})
		return
	}

	filePath := filepath.Join(uploadDir, file.Filename)
	if err := c.SaveUploadedFile(file, filePath); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save file"})
		return
	}

	content, err := extractContent(filePath, fileType)
	if err != nil {
		content = ""
	}

	document := config.Document{
		UserID:  userID,
		Name:    file.Filename,
		Type:    fileType,
		Size:    file.Size,
		Path:    filePath,
		Content: content,
	}

	if err := config.DB.Create(&document).Error; err != nil {
		os.Remove(filePath)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save document"})
		return
	}

	c.JSON(http.StatusCreated, document)
}

func DeleteDocument(c *gin.Context) {
	userID := c.GetString("user_id")
	documentID := c.Param("id")
	
	var document config.Document
	if err := config.DB.Where("id = ? AND user_id = ?", documentID, userID).First(&document).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Document not found"})
		return
	}

	os.Remove(document.Path)
	
	if err := config.DB.Delete(&document).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete document"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Document deleted successfully"})
}

func isValidFileType(fileType string) bool {
	validTypes := map[string]bool{
		"pdf":       true,
		"md":        true,
		"markdown":  true,
		"docx":      true,
		"txt":       true,
	}
	return validTypes[fileType]
}

func extractContent(filePath, fileType string) (string, error) {
	content, err := os.ReadFile(filePath)
	if err != nil {
		return "", err
	}
	return string(content), nil
}
