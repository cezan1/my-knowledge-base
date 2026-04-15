package routes

import (
	"knowledge-base/controllers"
	"knowledge-base/middleware"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(r *gin.Engine) {
	r.POST("/api/auth/register", controllers.Register)
	r.POST("/api/auth/login", controllers.Login)

	protected := r.Group("/api")
	protected.Use(middleware.AuthMiddleware())
	{
		protected.GET("/documents", controllers.GetDocuments)
		protected.POST("/documents", controllers.UploadDocument)
		protected.GET("/documents/:id", controllers.GetDocument)
		protected.DELETE("/documents/:id", controllers.DeleteDocument)
		
		protected.POST("/conversations", controllers.CreateConversation)
		protected.GET("/conversations", controllers.GetConversations)
		protected.GET("/conversations/:id", controllers.GetConversation)
		protected.POST("/conversations/:id/messages", controllers.SendMessage)
		
		protected.POST("/documents/:id/summary", controllers.GenerateSummary)
		protected.POST("/documents/:id/mindmap", controllers.GenerateMindMap)
	}
}
