package controllers

import (
	"net/http"
	"path/filepath"

	"github.com/gin-gonic/gin"
	"knowledge-base/application/document"
	domaindocument "knowledge-base/domain/document"
)

type DocumentController struct {
	uploadDocumentUseCase     *document.UploadDocumentUseCase
	getDocumentsUseCase       *document.GetDocumentsUseCase
	getDocumentUseCase        *document.GetDocumentUseCase
	deleteDocumentUseCase     *document.DeleteDocumentUseCase
	searchDocumentsUseCase    *document.SearchDocumentsUseCase
	fileStorage               document.FileStorage
	contentExtractor          document.ContentExtractor
}

func NewDocumentController(
	uploadDocumentUseCase *document.UploadDocumentUseCase,
	getDocumentsUseCase *document.GetDocumentsUseCase,
	getDocumentUseCase *document.GetDocumentUseCase,
	deleteDocumentUseCase *document.DeleteDocumentUseCase,
	searchDocumentsUseCase *document.SearchDocumentsUseCase,
	fileStorage document.FileStorage,
	contentExtractor document.ContentExtractor,
) *DocumentController {
	return &DocumentController{
		uploadDocumentUseCase:   uploadDocumentUseCase,
		getDocumentsUseCase:     getDocumentsUseCase,
		getDocumentUseCase:      getDocumentUseCase,
		deleteDocumentUseCase:   deleteDocumentUseCase,
		searchDocumentsUseCase:  searchDocumentsUseCase,
		fileStorage:             fileStorage,
		contentExtractor:        contentExtractor,
	}
}

func (c *DocumentController) Upload(ctx *gin.Context) {
	userID := ctx.GetString("user_id")

	file, err := ctx.FormFile("file")
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "file is required"})
		return
	}

	fileExt := filepath.Ext(file.Filename)
	fileType := fileExt[1:]

	src, err := file.Open()
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "failed to open file"})
		return
	}
	defer src.Close()

	fileBytes := make([]byte, file.Size)
	_, err = src.Read(fileBytes)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "failed to read file content"})
		return
	}

	savedPath, err := c.fileStorage.Save(document.FileData{
		FileName: file.Filename,
		Content:  fileBytes,
	})
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "failed to save file"})
		return
	}

	docType, err := domaindocument.DocumentTypeFromValue(fileType)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "unsupported file type"})
		return
	}

	content, err := c.contentExtractor.Extract(savedPath, docType)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "failed to extract content"})
		return
	}

	result, err := c.uploadDocumentUseCase.Execute(document.UploadDocumentCommand{
		UserID:    userID,
		FileName:  file.Filename,
		FileType:  fileType,
		FileSize:  file.Size,
		FilePath:  savedPath,
		Content:   content,
		Source:    "upload",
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

func (c *DocumentController) List(ctx *gin.Context) {
	userID := ctx.GetString("user_id")

	result, err := c.getDocumentsUseCase.Execute(document.GetDocumentsCommand{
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

func (c *DocumentController) Get(ctx *gin.Context) {
	var req struct {
		DocumentID string `json:"document_id" binding:"required"`
	}

	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	result, err := c.getDocumentUseCase.Execute(document.GetDocumentCommand{
		DocumentID: req.DocumentID,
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

func (c *DocumentController) Search(ctx *gin.Context) {
	var req struct {
		Query string `json:"query" binding:"required"`
	}

	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID := ctx.GetString("user_id")

	result, err := c.searchDocumentsUseCase.Execute(document.SearchDocumentsCommand{
		UserID: userID,
		Query:  req.Query,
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

func (c *DocumentController) Delete(ctx *gin.Context) {
	var req struct {
		DocumentID string `json:"document_id" binding:"required"`
	}

	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	result, err := c.deleteDocumentUseCase.Execute(document.DeleteDocumentCommand{
		DocumentID: req.DocumentID,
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