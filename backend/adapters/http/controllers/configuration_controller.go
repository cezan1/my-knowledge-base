package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"knowledge-base/domain/configuration"
)

type ConfigurationController struct {
	configRepo configuration.ConfigurationRepository
}

func NewConfigurationController(configRepo configuration.ConfigurationRepository) *ConfigurationController {
	return &ConfigurationController{configRepo: configRepo}
}

func (c *ConfigurationController) GetConfig(ctx *gin.Context) {
	var req struct {
		Key string `json:"key" binding:"required"`
	}
	
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"success": false, "error": err.Error()})
		return
	}
	
	config, err := c.configRepo.Get(configuration.ConfigurationKey(req.Key))
	if err == configuration.ErrConfigNotFound {
		ctx.JSON(http.StatusNotFound, gin.H{"success": false, "error": "配置不存在"})
		return
	}
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": err.Error()})
		return
	}
	
	ctx.JSON(http.StatusOK, gin.H{
		"success": true,
		"data": gin.H{
			"key":         config.Key(),
			"value":       config.Value(),
			"description": config.Description(),
		},
	})
}

func (c *ConfigurationController) GetConfigValue(ctx *gin.Context) {
	var req struct {
		Key string `json:"key" binding:"required"`
	}
	
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"success": false, "error": err.Error()})
		return
	}
	
	config, err := c.configRepo.Get(configuration.ConfigurationKey(req.Key))
	if err == configuration.ErrConfigNotFound {
		ctx.JSON(http.StatusNotFound, gin.H{"success": false, "error": "配置不存在"})
		return
	}
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": err.Error()})
		return
	}
	
	ctx.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    config.Value(),
	})
}

func (c *ConfigurationController) SetConfig(ctx *gin.Context) {
	var req struct {
		Key         string `json:"key" binding:"required"`
		Value       string `json:"value" binding:"required"`
		Description string `json:"description"`
	}
	
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"success": false, "error": err.Error()})
		return
	}
	
	err := c.configRepo.Set(configuration.ConfigurationKey(req.Key), req.Value, req.Description)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": err.Error()})
		return
	}
	
	ctx.JSON(http.StatusOK, gin.H{"success": true, "message": "配置更新成功"})
}

func (c *ConfigurationController) ListConfigs(ctx *gin.Context) {
	configs, err := c.configRepo.List()
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": err.Error()})
		return
	}
	
	var result []gin.H
	for _, config := range configs {
		result = append(result, gin.H{
			"key":         config.Key(),
			"value":       config.Value(),
			"description": config.Description(),
		})
	}
	
	ctx.JSON(http.StatusOK, gin.H{"success": true, "data": result})
}

func (c *ConfigurationController) DeleteConfig(ctx *gin.Context) {
	var req struct {
		Key string `json:"key" binding:"required"`
	}
	
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"success": false, "error": err.Error()})
		return
	}
	
	err := c.configRepo.Delete(configuration.ConfigurationKey(req.Key))
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": err.Error()})
		return
	}
	
	ctx.JSON(http.StatusOK, gin.H{"success": true, "message": "配置删除成功"})
}