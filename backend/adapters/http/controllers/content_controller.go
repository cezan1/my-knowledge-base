package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"knowledge-base/application/content"
)

type ContentController struct {
	generateSummaryUseCase *content.GenerateSummaryUseCase
	generateMindMapUseCase *content.GenerateMindMapUseCase
}

func NewContentController(
	generateSummaryUseCase *content.GenerateSummaryUseCase,
	generateMindMapUseCase *content.GenerateMindMapUseCase,
) *ContentController {
	return &ContentController{
		generateSummaryUseCase: generateSummaryUseCase,
		generateMindMapUseCase: generateMindMapUseCase,
	}
}

func (c *ContentController) GenerateSummary(ctx *gin.Context) {
	var req struct {
		DocumentID string `json:"document_id" binding:"required"`
	}

	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	result, err := c.generateSummaryUseCase.Execute(content.GenerateSummaryCommand{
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

func (c *ContentController) GenerateMindMap(ctx *gin.Context) {
	var req struct {
		DocumentID string `json:"document_id" binding:"required"`
	}

	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	result, err := c.generateMindMapUseCase.Execute(content.GenerateMindMapCommand{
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
