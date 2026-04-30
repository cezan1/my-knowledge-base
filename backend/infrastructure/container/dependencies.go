package container

import (
	"database/sql"
	"log"
	"os"

	"knowledge-base/adapters/external"
	httpAdapter "knowledge-base/adapters/http"
	"knowledge-base/adapters/http/controllers"
	"knowledge-base/adapters/persistence"
	"knowledge-base/application/content"
	"knowledge-base/application/conversation"
	"knowledge-base/application/document"
	"knowledge-base/application/user"

	"github.com/gin-gonic/gin"
)

type Container struct {
	DB                      *sql.DB
	AuthController          *controllers.AuthController
	UserController          *controllers.UserController
	DocumentController      *controllers.DocumentController
	ConversationController  *controllers.ConversationController
	ContentController       *controllers.ContentController
	AIController            *controllers.AIController
	ConfigurationController *controllers.ConfigurationController
	RAGController           *controllers.RAGController
}

func NewContainer(db *sql.DB) *Container {
	userRepo := persistence.NewUserRepositoryImpl(db)
	documentRepo := persistence.NewDocumentRepositoryImpl(db)
	conversationRepo := persistence.NewConversationRepositoryImpl(db)
	messageRepo := persistence.NewMessageRepositoryImpl(db)

	tokenGenerator := external.NewTokenGeneratorImpl()
	fileStorage := external.NewFileStorageImpl()
	contentExtractor := external.NewContentExtractorImpl()

	embeddingService := document.NewOpenAIEmbeddingService()
	vectorStore := document.NewMemoryVectorStore(embeddingService)
	ragService := document.NewRAGService(vectorStore, embeddingService)

	configRepo := persistence.NewConfigurationRepositoryImpl(db)

	apiKey := os.Getenv("BAILIAN_API_KEY")
	accessKeyID := os.Getenv("BAILIAN_ACCESS_KEY_ID")
	accessKeySecret := os.Getenv("BAILIAN_ACCESS_KEY_SECRET")
	modelName := os.Getenv("BAILIAN_MODEL_NAME")

	log.Printf("[DEBUG] 环境变量 - API Key: %s, Model: %s", apiKey[:min(8, len(apiKey))]+"...", modelName)

	if dbConfig, err := configRepo.Get("api_key"); err == nil && dbConfig != nil && dbConfig.Value() != "" {
		apiKey = dbConfig.Value()
		log.Printf("[DEBUG] 从数据库获取 API Key: %s", apiKey[:min(8, len(apiKey))]+"...")
	}
	if dbConfig, err := configRepo.Get("access_key_id"); err == nil && dbConfig != nil && dbConfig.Value() != "" {
		accessKeyID = dbConfig.Value()
	}
	if dbConfig, err := configRepo.Get("access_key_secret"); err == nil && dbConfig != nil && dbConfig.Value() != "" {
		accessKeySecret = dbConfig.Value()
	}

	fallbackAI := external.NewAIServiceImpl(configRepo)

	var aiService conversation.AIService
	if apiKey != "" {
		log.Printf("[DEBUG] 使用真实的 BailianAIService")
		primaryAI := external.NewBailianAIService(apiKey, accessKeyID, accessKeySecret, modelName, configRepo)
		aiService = external.NewFallbackAIService(primaryAI, fallbackAI)
	} else {
		log.Printf("[DEBUG] 使用模拟的 AIServiceImpl")
		aiService = fallbackAI
	}

	contentGenerator := external.NewContentGeneratorImpl()

	registerUserUseCase := user.NewRegisterUserUseCase(userRepo, nil)
	loginUserUseCase := user.NewLoginUserUseCase(userRepo, tokenGenerator)

	uploadDocumentUseCase := document.NewUploadDocumentUseCase(documentRepo, fileStorage, contentExtractor, nil)
	getDocumentsUseCase := document.NewGetDocumentsUseCase(documentRepo)
	getDocumentUseCase := document.NewGetDocumentUseCase(documentRepo)
	searchDocumentsUseCase := document.NewSearchDocumentsUseCase(documentRepo)
	deleteDocumentUseCase := document.NewDeleteDocumentUseCase(documentRepo, fileStorage, vectorStore)

	createConversationUseCase := conversation.NewCreateConversationUseCase(conversationRepo)
	getConversationsUseCase := conversation.NewGetConversationsUseCase(conversationRepo, messageRepo)
	getConversationUseCase := conversation.NewGetConversationUseCase(conversationRepo, messageRepo)
	sendMessageUseCase := conversation.NewSendMessageUseCase(conversationRepo, messageRepo, aiService, documentRepo)
	deleteConversationUseCase := conversation.NewDeleteConversationUseCase(conversationRepo, messageRepo)
	updateConversationTitleUseCase := conversation.NewUpdateConversationTitleUseCase(conversationRepo)

	generateSummaryUseCase := content.NewGenerateSummaryUseCase(documentRepo, contentGenerator)
	generateMindMapUseCase := content.NewGenerateMindMapUseCase(documentRepo, contentGenerator)

	authController := controllers.NewAuthController(registerUserUseCase, loginUserUseCase, userRepo)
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

	configurationController := controllers.NewConfigurationController(configRepo)

	ragController := controllers.NewRAGController(ragService)

	userController := controllers.NewUserController(userRepo)

	return &Container{
		DB:                      db,
		AuthController:          authController,
		UserController:          userController,
		DocumentController:      documentController,
		ConversationController:  conversationController,
		ContentController:       contentController,
		AIController:            aiController,
		ConfigurationController: configurationController,
		RAGController:           ragController,
	}
}

func (c *Container) RegisterRoutes(r *gin.Engine) {
	httpAdapter.RegisterRoutes(
		r,
		c.AuthController,
		c.UserController,
		c.DocumentController,
		c.ConversationController,
		c.ContentController,
		c.AIController,
		c.ConfigurationController,
		c.RAGController,
	)
}
