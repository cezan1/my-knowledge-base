package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"knowledge-base/application/document"
)

type DocumentController struct {
	uploadDocumentUseCase   *document.UploadDocumentUseCase
	getDocumentsUseCase     *document.GetDocumentsUseCase
	getDocumentUseCase      *document.GetDocumentUseCase
	deleteDocumentUseCase   *document.DeleteDocumentUseCase
}

func NewDocumentController(
	uploadDocumentUseCase *document.UploadDocumentUseCase,
	getDocumentsUseCase *document.GetDocumentsUseCase,
	getDocumentUseCase *document.GetDocumentUseCase,
	deleteDocumentUseCase *document.DeleteDocumentUseCase,
) *DocumentController {
	return &DocumentController{
		uploadDocumentUseCase: uploadDocumentUseCase,
		getDocumentsUseCase:   getDocumentsUseCase,
		getDocumentUseCase:    getDocumentUseCase,
		deleteDocumentUseCase: deleteDocumentUseCase,
	}
}

func (c *DocumentController) Upload(ctx *gin.Context) {
	userID := ctx.GetString("user_id")
	
	file, err := ctx.FormFile("file")
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "file is required"})
		return
	}

	fileType := file.Filename[len(file.Filename)-3:]
	
	content := "Sample document content"

	result, err := c.uploadDocumentUseCase.Execute(document.UploadDocumentCommand{
		UserID:    userID,
		FileName:  file.Filename,
		FileType:  fileType,
		FileSize:  file.Size,
		FilePath:  "./uploads/" + file.Filename,
		Content:   content,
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
