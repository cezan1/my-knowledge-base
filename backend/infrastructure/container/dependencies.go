package container

import (
	"database/sql"

	"knowledge-base/adapters/external"
	"knowledge-base/adapters/http"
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
}

func NewContainer(db *sql.DB) *Container {
	userRepo := persistence.NewUserRepositoryImpl(db)
	documentRepo := persistence.NewDocumentRepositoryImpl(db)
	conversationRepo := persistence.NewConversationRepositoryImpl(db)
	messageRepo := persistence.NewMessageRepositoryImpl(db)

	tokenGenerator := external.NewTokenGeneratorImpl()
	fileStorage := external.NewFileStorageImpl()
	aiService := external.NewAIServiceImpl()
	contentGenerator := external.NewContentGeneratorImpl()

	registerUserUseCase := user.NewRegisterUserUseCase(userRepo, nil)
	loginUserUseCase := user.NewLoginUserUseCase(userRepo, tokenGenerator)

	uploadDocumentUseCase := document.NewUploadDocumentUseCase(documentRepo, nil)
	getDocumentsUseCase := document.NewGetDocumentsUseCase(documentRepo)
	getDocumentUseCase := document.NewGetDocumentUseCase(documentRepo)
	deleteDocumentUseCase := document.NewDeleteDocumentUseCase(documentRepo, fileStorage)

	createConversationUseCase := conversation.NewCreateConversationUseCase(conversationRepo)
	getConversationsUseCase := conversation.NewGetConversationsUseCase(conversationRepo)
	getConversationUseCase := conversation.NewGetConversationUseCase(conversationRepo, messageRepo)
	sendMessageUseCase := conversation.NewSendMessageUseCase(conversationRepo, messageRepo, aiService, documentRepo)

	generateSummaryUseCase := content.NewGenerateSummaryUseCase(documentRepo, contentGenerator)
	generateMindMapUseCase := content.NewGenerateMindMapUseCase(documentRepo, contentGenerator)

	authController := controllers.NewAuthController(registerUserUseCase, loginUserUseCase)
	documentController := controllers.NewDocumentController(
		uploadDocumentUseCase,
		getDocumentsUseCase,
		getDocumentUseCase,
		deleteDocumentUseCase,
	)
	conversationController := controllers.NewConversationController(
		createConversationUseCase,
		getConversationsUseCase,
		getConversationUseCase,
		sendMessageUseCase,
	)
	contentController := controllers.NewContentController(
		generateSummaryUseCase,
		generateMindMapUseCase,
	)

	return &Container{
		DB:                       db,
		AuthController:           authController,
		DocumentController:       documentController,
		ConversationController:   conversationController,
		ContentController:        contentController,
	}
}

func (c *Container) RegisterRoutes(r *http.Engine) {
	http.RegisterRoutes(
		r,
		c.AuthController,
		c.DocumentController,
		c.ConversationController,
		c.ContentController,
	)
}
