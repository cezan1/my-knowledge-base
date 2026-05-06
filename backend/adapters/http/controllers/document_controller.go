package controllers

import (
	"io"
	"log"
	"net/http"
	"path/filepath"

	"knowledge-base/application/document"
	domaindocument "knowledge-base/domain/document"

	"github.com/gin-gonic/gin"
)

type DocumentController struct {
	uploadDocumentUseCase  *document.UploadDocumentUseCase
	getDocumentsUseCase    *document.GetDocumentsUseCase
	getDocumentUseCase     *document.GetDocumentUseCase
	deleteDocumentUseCase  *document.DeleteDocumentUseCase
	searchDocumentsUseCase *document.SearchDocumentsUseCase
	fileStorage            document.FileStorage
	contentExtractor       document.ContentExtractor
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
		uploadDocumentUseCase:  uploadDocumentUseCase,
		getDocumentsUseCase:    getDocumentsUseCase,
		getDocumentUseCase:     getDocumentUseCase,
		deleteDocumentUseCase:  deleteDocumentUseCase,
		searchDocumentsUseCase: searchDocumentsUseCase,
		fileStorage:            fileStorage,
		contentExtractor:       contentExtractor,
	}
}

func (c *DocumentController) Upload(ctx *gin.Context) {
	userID := ctx.GetString("user_id")
	log.Printf("[DEBUG] Upload attempt - UserID: %s, Content-Type: %s", userID, ctx.ContentType())

	err := ctx.Request.ParseMultipartForm(8 << 20)
	if err != nil {
		log.Printf("[ERROR] Upload failed - Parse multipart form: %v", err)
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "failed to parse form", "detail": err.Error()})
		return
	}

	files := ctx.Request.MultipartForm.File["file"]
	if len(files) == 0 {
		log.Printf("[ERROR] Upload failed - No file provided")
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "file is required"})
		return
	}

	file := files[0]
	log.Printf("[DEBUG] Upload - File received: %s, Size: %d bytes", file.Filename, file.Size)

	fileExt := filepath.Ext(file.Filename)
	fileType := fileExt[1:]
	log.Printf("[DEBUG] Upload - File type: %s", fileType)

	docType, err := domaindocument.DocumentTypeFromValue(fileType)
	if err != nil {
		log.Printf("[ERROR] Upload failed - Document type: %v", err)
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "unsupported file type", "detail": err.Error()})
		return
	}

	src, err := file.Open()
	if err != nil {
		log.Printf("[ERROR] Upload failed - Open file: %v", err)
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "failed to open file", "detail": err.Error()})
		return
	}
	defer src.Close()

	fileBytes, err := io.ReadAll(src)
	if err != nil {
		log.Printf("[ERROR] Upload failed - Read file: %v", err)
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "failed to read file content", "detail": err.Error()})
		return
	}
	actualSize := int64(len(fileBytes))
	log.Printf("[DEBUG] Upload - File content read, length: %d bytes", actualSize)
	log.Printf("[DEBUG] Upload - First 100 bytes: %s", string(fileBytes[:min(actualSize, 100)]))

	savedPath, err := c.fileStorage.Save(document.FileData{
		UserID:   userID,
		FileName: file.Filename,
		Content:  fileBytes,
	})
	if err != nil {
		log.Printf("[ERROR] Upload failed - Save file: %v", err)
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "failed to save file", "detail": err.Error()})
		return
	}
	log.Printf("[DEBUG] Upload - File saved to: %s", savedPath)

	content, err := c.contentExtractor.Extract(savedPath, docType)
	if err != nil {
		log.Printf("[ERROR] Upload failed - Extract content: %v", err)
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "failed to extract content", "detail": err.Error()})
		return
	}
	log.Printf("[DEBUG] Upload - Content extracted, length: %d", len(content))

	result, err := c.uploadDocumentUseCase.Execute(document.UploadDocumentCommand{
		UserID:   userID,
		FileName: file.Filename,
		FileType: fileType,
		FileSize: actualSize,
		FilePath: savedPath,
		Content:  content,
		Source:   "upload",
	})
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	if result.IsErr() {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": result.UnwrapErr().Error()})
		return
	}

	ctx.JSON(http.StatusCreated, gin.H{
		"success": true,
		"data":    result.Unwrap(),
		"message": "Document uploaded successfully",
	})
}

func min(a, b int64) int64 {
	if a < b {
		return a
	}
	return b
}

func (c *DocumentController) List(ctx *gin.Context) {
	userID := ctx.GetString("user_id")
	log.Printf("[DEBUG] List documents for user: %s", userID)

	result, err := c.getDocumentsUseCase.Execute(document.GetDocumentsCommand{
		UserID: userID,
	})
	if err != nil {
		log.Printf("[ERROR] List documents failed: %v", err)
		ctx.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": err.Error()})
		return
	}

	if result.IsErr() {
		log.Printf("[ERROR] List documents result error: %v", result.UnwrapErr())
		ctx.JSON(http.StatusBadRequest, gin.H{"success": false, "error": result.UnwrapErr().Error()})
		return
	}

	documents := result.Unwrap()
	log.Printf("[DEBUG] Found %d documents for user %s", len(documents.Documents), userID)
	ctx.JSON(http.StatusOK, gin.H{"success": true, "data": documents.Documents})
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
		log.Printf("[ERROR] Delete - Bind error: %v", err)
		ctx.JSON(http.StatusBadRequest, gin.H{"success": false, "error": err.Error()})
		return
	}

	log.Printf("[DEBUG] Delete document - ID: %s", req.DocumentID)
	result, err := c.deleteDocumentUseCase.Execute(document.DeleteDocumentCommand{
		DocumentID: req.DocumentID,
	})
	if err != nil {
		log.Printf("[ERROR] Delete - UseCase error: %v", err)
		ctx.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": err.Error()})
		return
	}

	if result.IsErr() {
		log.Printf("[ERROR] Delete - Result error: %v", result.UnwrapErr())
		ctx.JSON(http.StatusNotFound, gin.H{"success": false, "error": result.UnwrapErr().Error()})
		return
	}

	log.Printf("[DEBUG] Delete document - Success")
	ctx.JSON(http.StatusOK, gin.H{"success": true, "message": "Document deleted successfully"})
}
