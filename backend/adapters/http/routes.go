package http

import (
	"knowledge-base/adapters/http/controllers"
	"knowledge-base/adapters/http/middleware"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(
	r *gin.Engine,
	authController *controllers.AuthController,
	userController *controllers.UserController,
	documentController *controllers.DocumentController,
	conversationController *controllers.ConversationController,
	contentController *controllers.ContentController,
	aiController *controllers.AIController,
	configController *controllers.ConfigurationController,
	ragController *controllers.RAGController,
) {
	r.POST("/api/auth/register", authController.Register)
	r.POST("/api/auth/login", authController.Login)

	r.GET("/api/users/avatar/:user_id/:ext", userController.ServeAvatar)

	protected := r.Group("/api")
	protected.Use(middleware.AuthMiddleware())
	{
		protected.POST("/users/profile", userController.GetProfile)
		protected.POST("/users/update", userController.UpdateProfile)

		protected.POST("/documents/upload", documentController.Upload)
		protected.POST("/documents/list", documentController.List)
		protected.POST("/documents/get", documentController.Get)
		protected.POST("/documents/search", documentController.Search)
		protected.POST("/documents/delete", documentController.Delete)

		protected.POST("/conversations/create", conversationController.Create)
		protected.POST("/conversations/list", conversationController.List)
		protected.POST("/conversations/get", conversationController.Get)
		protected.POST("/conversations/send-message", conversationController.SendMessage)
		protected.POST("/conversations/delete", conversationController.Delete)
		protected.POST("/conversations/update-title", conversationController.UpdateTitle)

		protected.POST("/documents/summary", contentController.GenerateSummary)
		protected.POST("/documents/mindmap", contentController.GenerateMindMap)

		protected.POST("/ai/models", aiController.ListModels)

		protected.POST("/config/get", configController.GetConfig)
		protected.POST("/config/value", configController.GetConfigValue)
		protected.POST("/config", configController.SetConfig)
		protected.POST("/configs", configController.ListConfigs)
		protected.POST("/config/delete", configController.DeleteConfig)

		protected.POST("/rag/retrieve", ragController.Retrieve)
		protected.POST("/rag/query", ragController.Query)
		protected.POST("/rag/index/delete", ragController.DeleteFromIndex)
	}
}
