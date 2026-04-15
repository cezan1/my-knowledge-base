package http

import (
	"github.com/gin-gonic/gin"
	"knowledge-base/adapters/http/controllers"
	"knowledge-base/adapters/http/middleware"
)

func RegisterRoutes(
	r *gin.Engine,
	authController *controllers.AuthController,
	documentController *controllers.DocumentController,
	conversationController *controllers.ConversationController,
	contentController *controllers.ContentController,
) {
	r.POST("/api/auth/register", authController.Register)
	r.POST("/api/auth/login", authController.Login)

	protected := r.Group("/api")
	protected.Use(middleware.AuthMiddleware())
	{
		protected.POST("/documents/upload", documentController.Upload)
		protected.POST("/documents/list", documentController.List)
		protected.POST("/documents/get", documentController.Get)
		protected.POST("/documents/delete", documentController.Delete)

		protected.POST("/conversations/create", conversationController.Create)
		protected.POST("/conversations/list", conversationController.List)
		protected.POST("/conversations/get", conversationController.Get)
		protected.POST("/conversations/send-message", conversationController.SendMessage)

		protected.POST("/documents/summary", contentController.GenerateSummary)
		protected.POST("/documents/mindmap", contentController.GenerateMindMap)
	}
}
