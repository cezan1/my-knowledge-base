package container

import (
	"database/sql"
	"os"

	"github.com/gin-gonic/gin"
	"knowledge-base/adapters/external"
	httpAdapter "knowledge-base/adapters/http"
	"knowledge-base/adapters/http/controllers"
	"knowledge-base/adapters/persistence"
	"knowledge-base/application/conversation"
	"knowledge-base/application/content"
	"knowledge-base/application/document"
	"knowledge-base/application/user"
)

type Container struct {
	DB                       *sql.DB
	AuthController           *controllers.AuthController
	DocumentController       *controllers.DocumentController
	ConversationController   *controllers.ConversationController
	ContentController        *controllers.ContentController
	AIController             *controllers.AIController
	ConfigurationController  *controllers.ConfigurationController
}

func NewContainer(db *sql.DB) *Container {
	userRepo := persistence.NewUserRepositoryImpl(db)
	documentRepo := persistence.NewDocumentRepositoryImpl(db)
	conversationRepo := persistence.NewConversationRepositoryImpl(db)
	messageRepo := persistence.NewMessageRepositoryImpl(db)

	tokenGenerator := external.NewTokenGeneratorImpl()
	fileStorage := external.NewFileStorageImpl()
	contentExtractor := external.NewContentExtractorImpl()
	
	apiKey := os.Getenv("BAILIAN_API_KEY")
	accessKeyID := os.Getenv("BAILIAN_ACCESS_KEY_ID")
	accessKeySecret := os.Getenv("BAILIAN_ACCESS_KEY_SECRET")
	modelName := os.Getenv("BAILIAN_MODEL_NAME")
	
	fallbackAI := external.NewAIServiceImpl()
	
	var aiService conversation.AIService
	if apiKey != "" && accessKeyID != "" && accessKeySecret != "" {
		primaryAI := external.NewBailianAIService(apiKey, accessKeyID, accessKeySecret, modelName)
		aiService = external.NewFallbackAIService(primaryAI, fallbackAI)
	} else {
		aiService = fallbackAI
	}
	
	contentGenerator := external.NewContentGeneratorImpl()

	registerUserUseCase := user.NewRegisterUserUseCase(userRepo, nil)
	loginUserUseCase := user.NewLoginUserUseCase(userRepo, tokenGenerator)

	uploadDocumentUseCase := document.NewUploadDocumentUseCase(documentRepo, fileStorage, contentExtractor, nil)
	getDocumentsUseCase := document.NewGetDocumentsUseCase(documentRepo)
	getDocumentUseCase := document.NewGetDocumentUseCase(documentRepo)
	searchDocumentsUseCase := document.NewSearchDocumentsUseCase(documentRepo)
	deleteDocumentUseCase := document.NewDeleteDocumentUseCase(documentRepo, fileStorage)

	createConversationUseCase := conversation.NewCreateConversationUseCase(conversationRepo)
	getConversationsUseCase := conversation.NewGetConversationsUseCase(conversationRepo, messageRepo)
	getConversationUseCase := conversation.NewGetConversationUseCase(conversationRepo, messageRepo)
	sendMessageUseCase := conversation.NewSendMessageUseCase(conversationRepo, messageRepo, aiService, documentRepo)
	deleteConversationUseCase := conversation.NewDeleteConversationUseCase(conversationRepo, messageRepo)
	updateConversationTitleUseCase := conversation.NewUpdateConversationTitleUseCase(conversationRepo)

	generateSummaryUseCase := content.NewGenerateSummaryUseCase(documentRepo, contentGenerator)
	generateMindMapUseCase := content.NewGenerateMindMapUseCase(documentRepo, contentGenerator)

	authController := controllers.NewAuthController(registerUserUseCase, loginUserUseCase)
	documentController := controllers.NewDocumentController(
		uploadDocumentUseCase,
		getDocumentsUseCase,
		getDocumentUseCase,
		deleteDocumentUseCase,
		searchDocumentsUseCase,
		fileStorage,
		contentExtractor,
	)
	conversationController := controllers.NewConversationController(
		createConversationUseCase,
		getConversationsUseCase,
		getConversationUseCase,
		sendMessageUseCase,
		deleteConversationUseCase,
		updateConversationTitleUseCase,
	)
	contentController := controllers.NewContentController(
		generateSummaryUseCase,
		generateMindMapUseCase,
	)

	aiController := controllers.NewAIController(aiService)

	configRepo := persistence.NewConfigurationRepositoryImpl(db)
	configurationController := controllers.NewConfigurationController(configRepo)

	return &Container{
		DB:                       db,
		AuthController:           authController,
		DocumentController:       documentController,
		ConversationController:   conversationController,
		ContentController:        contentController,
		AIController:             aiController,
		ConfigurationController:  configurationController,
	}
}

func (c *Container) RegisterRoutes(r *gin.Engine) {
	httpAdapter.RegisterRoutes(
		r,
		c.AuthController,
		c.DocumentController,
		c.ConversationController,
		c.ContentController,
		c.AIController,
		c.ConfigurationController,
	)
}
