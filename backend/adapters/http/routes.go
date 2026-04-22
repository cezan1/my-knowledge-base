package http

import (
	"knowledge-base/adapters/http/controllers"
	"knowledge-base/adapters/http/middleware"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(
	r *gin.Engine,
	authController *controllers.AuthController,
	documentController *controllers.DocumentController,
	conversationController *controllers.ConversationController,
	contentController *controllers.ContentController,
	aiController *controllers.AIController,
	configController *controllers.ConfigurationController,
) {
	r.POST("/api/auth/register", authController.Register)
	r.POST("/api/auth/login", authController.Login)

	protected := r.Group("/api")
	// 应用认证中间件，保护后续所有路由
	protected.Use(middleware.AuthMiddleware())
	{
		// 文档管理相关接口
		protected.POST("/documents/upload", documentController.Upload) // 上传文档
		protected.POST("/documents/list", documentController.List)     // 获取文档列表
		protected.POST("/documents/get", documentController.Get)       // 获取单个文档
		protected.POST("/documents/search", documentController.Search) // 搜索文档
		protected.POST("/documents/delete", documentController.Delete) // 删除文档

		// 对话管理相关接口
		protected.POST("/conversations/create", conversationController.Create)            // 创建对话
		protected.POST("/conversations/list", conversationController.List)                // 获取对话列表
		protected.POST("/conversations/get", conversationController.Get)                  // 获取单个对话
		protected.POST("/conversations/send-message", conversationController.SendMessage) // 发送消息
		protected.POST("/conversations/delete", conversationController.Delete)            // 删除对话
		protected.POST("/conversations/update-title", conversationController.UpdateTitle) // 更新对话标题

		// 内容生成相关接口
		protected.POST("/documents/summary", contentController.GenerateSummary) // 生成文档摘要
		protected.POST("/documents/mindmap", contentController.GenerateMindMap) // 生成思维导图

		// AI 相关接口
		protected.POST("/ai/models", aiController.ListModels) // 获取可用模型列表

		// 配置管理相关接口
		protected.GET("/config/:key", configController.GetConfig)            // 获取配置详情
		protected.GET("/config/:key/value", configController.GetConfigValue) // 获取配置值
		protected.POST("/config", configController.SetConfig)                // 设置配置
		protected.GET("/configs", configController.ListConfigs)              // 获取所有配置
		protected.DELETE("/config/:key", configController.DeleteConfig)      // 删除配置
	}
}
