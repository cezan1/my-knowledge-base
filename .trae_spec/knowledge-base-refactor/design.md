# 个人知识库重构项目设计文档

## 1. 限界上下文识别

### 1.1 用户上下文 (User Context)
**用例**: UC-001 用户注册, UC-002 用户登录  
**核心聚合**: User  
**关键概念**: 用户认证、密码加密、JWT Token

### 1.2 文档上下文 (Document Context)
**用例**: UC-003 文档上传, UC-004 文档列表, UC-005 文档删除  
**核心聚合**: Document  
**关键概念**: 文件存储、内容提取、文档元数据

### 1.3 对话上下文 (Conversation Context)
**用例**: UC-006 发送消息, UC-007 获取对话历史, UC-008 创建对话  
**核心聚合**: Conversation、Message  
**关键概念**: 消息交互、AI 回复、引用来源

### 1.4 内容生成上下文 (Content Generation Context)
**用例**: UC-009 生成摘要, UC-010 生成思维导图  
**核心聚合**: GeneratedContent  
**关键概念**: AI 生成、摘要、思维导图

### 1.5 上下文关系图

```
┌─────────────────┐      Shared Kernel      ┌─────────────────┐
│   User Context  │◄────────────────────────►│ Document Context│
│                 │     UserId, Email        │                 │
└────────┬────────┘                          └────────┬────────┘
         │                                           │
         │ UserId                                     │ DocumentId
         ▼                                           ▼
┌─────────────────┐                          ┌─────────────────┐
│Conversation Ctx │◄─────────────────────────►│ Content Gen Ctx │
│                 │     ConversationId        │                 │
└─────────────────┘                          └─────────────────┘
```

## 2. 聚合设计

### 2.1 User 聚合

```typescript
class User {
  private constructor(
    readonly id: UserId,
    readonly email: Email,
    readonly passwordHash: PasswordHash,
    readonly name: UserName,
    readonly createdAt: DateTime
  ) {}

  static create(email: Email, password: Password, name: UserName): User {
    const passwordHash = PasswordHash.fromPassword(password)
    return new User(UserId.generate(), email, passwordHash, name, DateTime.now())
  }

  static reconstitute(data: UserData): User {
    return new User(
      new UserId(data.id),
      new Email(data.email),
      new PasswordHash(data.passwordHash),
      new UserName(data.name),
      DateTime.fromString(data.createdAt)
    )
  }

  matchesPassword(password: Password): boolean {
    return this.passwordHash.matches(password)
  }
}
```

### 2.2 Document 聚合

```typescript
class Document {
  private constructor(
    readonly id: DocumentId,
    readonly userId: UserId,
    readonly name: DocumentName,
    readonly type: DocumentType,
    readonly size: FileSize,
    readonly path: FilePath,
    readonly content: DocumentContent,
    readonly createdAt: DateTime
  ) {}

  static create(userId: UserId, name: DocumentName, type: DocumentType, 
                size: FileSize, path: FilePath, content: DocumentContent): Document {
    return new Document(
      DocumentId.generate(),
      userId,
      name,
      type,
      size,
      path,
      content,
      DateTime.now()
    )
  }

  static reconstitute(data: DocumentData): Document {
    return new Document(
      new DocumentId(data.id),
      new UserId(data.userId),
      new DocumentName(data.name),
      new DocumentType(data.type),
      new FileSize(data.size),
      new FilePath(data.path),
      new DocumentContent(data.content),
      DateTime.fromString(data.createdAt)
    )
  }
}
```

### 2.3 Conversation 聚合

```typescript
class Conversation {
  private _messages: Message[] = []

  private constructor(
    readonly id: ConversationId,
    readonly userId: UserId,
    readonly title: ConversationTitle,
    readonly createdAt: DateTime
  ) {}

  static create(userId: UserId, title: ConversationTitle): Conversation {
    return new Conversation(
      ConversationId.generate(),
      userId,
      title,
      DateTime.now()
    )
  }

  static reconstitute(data: ConversationData, messages: Message[]): Conversation {
    const conversation = new Conversation(
      new ConversationId(data.id),
      new UserId(data.userId),
      new ConversationTitle(data.title),
      DateTime.fromString(data.createdAt)
    )
    conversation._messages = messages
    return conversation
  }

  addMessage(role: MessageRole, content: MessageContent, citations: Citation[]): Message {
    const message = Message.create(this.id, role, content, citations)
    this._messages.push(message)
    return message
  }

  get messages(): readonly Message[] {
    return [...this._messages]
  }
}
```

### 2.4 Message 实体

```typescript
class Message {
  private constructor(
    readonly id: MessageId,
    readonly conversationId: ConversationId,
    readonly role: MessageRole,
    readonly content: MessageContent,
    readonly citations: readonly Citation[],
    readonly createdAt: DateTime
  ) {}

  static create(conversationId: ConversationId, role: MessageRole, 
                content: MessageContent, citations: Citation[]): Message {
    return new Message(
      MessageId.generate(),
      conversationId,
      role,
      content,
      citations,
      DateTime.now()
    )
  }
}
```

## 3. 领域事件

### 3.1 UserRegistered
```typescript
class UserRegistered implements DomainEvent {
  readonly occurredAt: DateTime
  constructor(readonly userId: UserId, readonly email: Email) {
    this.occurredAt = DateTime.now()
  }
}
```

### 3.2 DocumentUploaded
```typescript
class DocumentUploaded implements DomainEvent {
  readonly occurredAt: DateTime
  constructor(readonly documentId: DocumentId, readonly userId: UserId) {
    this.occurredAt = DateTime.now()
  }
}
```

### 3.3 MessageAdded
```typescript
class MessageAdded implements DomainEvent {
  readonly occurredAt: DateTime
  constructor(readonly messageId: MessageId, readonly conversationId: ConversationId) {
    this.occurredAt = DateTime.now()
  }
}
```

## 4. 类型化错误

### 4.1 用户上下文错误
```typescript
type UserError = 
  | EmailAlreadyExistsError
  | InvalidCredentialsError
  | UserNotFoundError

class EmailAlreadyExistsError {
  readonly _tag = 'EmailAlreadyExistsError'
  constructor(readonly email: Email) {}
}

class InvalidCredentialsError {
  readonly _tag = 'InvalidCredentialsError'
}

class UserNotFoundError {
  readonly _tag = 'UserNotFoundError'
  constructor(readonly userId: UserId) {}
}
```

### 4.2 文档上下文错误
```typescript
type DocumentError =
  | DocumentNotFoundError
  | UnsupportedFileTypeError
  | FileTooLargeError

class DocumentNotFoundError {
  readonly _tag = 'DocumentNotFoundError'
  constructor(readonly documentId: DocumentId) {}
}

class UnsupportedFileTypeError {
  readonly _tag = 'UnsupportedFileTypeError'
  constructor(readonly type: string) {}
}

class FileTooLargeError {
  readonly _tag = 'FileTooLargeError'
  constructor(readonly maxSize: FileSize, readonly actualSize: FileSize) {}
}
```

## 5. 用例交互器设计

### 5.1 RegisterUserUseCase

```typescript
interface RegisterUserCommand {
  email: string
  password: string
  name: string
}

interface RegisterUserResult {
  userId: string
  email: string
  name: string
}

class RegisterUserUseCase {
  constructor(
    private readonly userRepository: UserRepository,
    private readonly eventPublisher: DomainEventPublisher
  ) {}

  async execute(cmd: RegisterUserCommand): Promise<Result<RegisterUserResult, UserError>> {
    // Step 1: 验证邮箱是否已存在
    const existingUser = await this.userRepository.findByEmail(new Email(cmd.email))
    if (existingUser) {
      return err(new EmailAlreadyExistsError(new Email(cmd.email)))
    }

    // Step 2: 创建用户
    const user = User.create(
      new Email(cmd.email),
      new Password(cmd.password),
      new UserName(cmd.name)
    )

    // Step 3: 保存用户
    await this.userRepository.save(user)

    // Step 4: 发布事件
    await this.eventPublisher.publish(new UserRegistered(user.id, user.email))

    return ok({
      userId: user.id.value,
      email: user.email.value,
      name: user.name.value
    })
  }
}
```

### 5.2 LoginUserUseCase

```typescript
interface LoginUserCommand {
  email: string
  password: string
}

interface LoginUserResult {
  token: string
  userId: string
  email: string
}

class LoginUserUseCase {
  constructor(
    private readonly userRepository: UserRepository,
    private readonly tokenGenerator: TokenGenerator
  ) {}

  async execute(cmd: LoginUserCommand): Promise<Result<LoginUserResult, UserError>> {
    // Step 1: 查找用户
    const user = await this.userRepository.findByEmail(new Email(cmd.email))
    if (!user) {
      return err(new InvalidCredentialsError())
    }

    // Step 2: 验证密码
    if (!user.matchesPassword(new Password(cmd.password))) {
      return err(new InvalidCredentialsError())
    }

    // Step 3: 生成 Token
    const token = await this.tokenGenerator.generate(user.id)

    return ok({
      token,
      userId: user.id.value,
      email: user.email.value
    })
  }
}
```

### 5.3 UploadDocumentUseCase

```typescript
interface UploadDocumentCommand {
  userId: string
  fileName: string
  fileType: string
  fileSize: number
  filePath: string
  content: string
}

interface UploadDocumentResult {
  documentId: string
  name: string
}

class UploadDocumentUseCase {
  constructor(
    private readonly documentRepository: DocumentRepository,
    private readonly eventPublisher: DomainEventPublisher
  ) {}

  async execute(cmd: UploadDocumentCommand): Promise<Result<UploadDocumentResult, DocumentError>> {
    // Step 1: 验证文件类型
    try {
      new DocumentType(cmd.fileType)
    } catch {
      return err(new UnsupportedFileTypeError(cmd.fileType))
    }

    // Step 2: 创建文档
    const document = Document.create(
      new UserId(cmd.userId),
      new DocumentName(cmd.fileName),
      new DocumentType(cmd.fileType),
      new FileSize(cmd.fileSize),
      new FilePath(cmd.filePath),
      new DocumentContent(cmd.content)
    )

    // Step 3: 保存文档
    await this.documentRepository.save(document)

    // Step 4: 发布事件
    await this.eventPublisher.publish(new DocumentUploaded(document.id, document.userId))

    return ok({
      documentId: document.id.value,
      name: document.name.value
    })
  }
}
```

### 5.4 SendMessageUseCase

```typescript
interface SendMessageCommand {
  userId: string
  conversationId: string | null
  content: string
}

interface SendMessageResult {
  conversationId: string
  userMessageId: string
  assistantMessageId: string
  assistantContent: string
}

class SendMessageUseCase {
  constructor(
    private readonly conversationRepository: ConversationRepository,
    private readonly messageRepository: MessageRepository,
    private readonly aiService: AIService,
    private readonly documentRepository: DocumentRepository
  ) {}

  async execute(cmd: SendMessageCommand): Promise<Result<SendMessageResult, ConversationError>> {
    // Step 1: 获取或创建对话
    let conversation: Conversation
    if (cmd.conversationId) {
      conversation = await this.conversationRepository.findById(new ConversationId(cmd.conversationId))
      if (!conversation) {
        return err(new ConversationNotFoundError(new ConversationId(cmd.conversationId)))
      }
    } else {
      conversation = Conversation.create(
        new UserId(cmd.userId),
        new ConversationTitle('新对话')
      )
      await this.conversationRepository.save(conversation)
    }

    // Step 2: 添加用户消息
    const userMessage = conversation.addMessage(
      MessageRole.User,
      new MessageContent(cmd.content),
      []
    )
    await this.messageRepository.save(userMessage)

    // Step 3: 获取用户文档
    const documents = await this.documentRepository.findByUserId(new UserId(cmd.userId))

    // Step 4: 调用 AI 服务生成回复
    const aiResponse = await this.aiService.generateResponse(cmd.content, documents)

    // Step 5: 添加助手消息
    const citations = aiResponse.citations.map(c => new Citation(c))
    const assistantMessage = conversation.addMessage(
      MessageRole.Assistant,
      new MessageContent(aiResponse.content),
      citations
    )
    await this.messageRepository.save(assistantMessage)

    return ok({
      conversationId: conversation.id.value,
      userMessageId: userMessage.id.value,
      assistantMessageId: assistantMessage.id.value,
      assistantContent: assistantMessage.content.value
    })
  }
}
```

## 6. 端口定义

### 6.1 用户上下文端口

```typescript
interface UserRepository {
  save(user: User): Promise<void>
  findById(id: UserId): Promise<User | null>
  findByEmail(email: Email): Promise<User | null>
}

interface TokenGenerator {
  generate(userId: UserId): Promise<string>
}
```

### 6.2 文档上下文端口

```typescript
interface DocumentRepository {
  save(document: Document): Promise<void>
  findById(id: DocumentId): Promise<Document | null>
  findByUserId(userId: UserId): Promise<Document[]>
  delete(id: DocumentId): Promise<void>
}

interface FileStorage {
  save(file: FileData): Promise<string>
  delete(path: string): Promise<void>
}

interface ContentExtractor {
  extract(filePath: string, type: DocumentType): Promise<string>
}
```

### 6.3 对话上下文端口

```typescript
interface ConversationRepository {
  save(conversation: Conversation): Promise<void>
  findById(id: ConversationId): Promise<Conversation | null>
  findByUserId(userId: UserId): Promise<Conversation[]>
}

interface MessageRepository {
  save(message: Message): Promise<void>
  findByConversationId(conversationId: ConversationId): Promise<Message[]>
}

interface AIService {
  generateResponse(query: string, documents: Document[]): Promise<AIResponse>
}
```

### 6.4 内容生成上下文端口

```typescript
interface ContentGenerator {
  generateSummary(document: Document): Promise<string>
  generateMindMap(document: Document): Promise<MindMapData>
}
```

### 6.5 通用端口

```typescript
interface DomainEventPublisher {
  publish(event: DomainEvent): Promise<void>
  publishAll(events: DomainEvent[]): Promise<void>
}
```

## 7. 目录结构

```
backend/
├── domain/
│   ├── user/
│   │   ├── User.ts
│   │   ├── UserId.ts
│   │   ├── Email.ts
│   │   ├── Password.ts
│   │   ├── PasswordHash.ts
│   │   ├── UserName.ts
│   │   ├── errors.ts
│   │   └── events.ts
│   ├── document/
│   │   ├── Document.ts
│   │   ├── DocumentId.ts
│   │   ├── DocumentName.ts
│   │   ├── DocumentType.ts
│   │   ├── FileSize.ts
│   │   ├── FilePath.ts
│   │   ├── DocumentContent.ts
│   │   ├── errors.ts
│   │   └── events.ts
│   ├── conversation/
│   │   ├── Conversation.ts
│   │   ├── ConversationId.ts
│   │   ├── ConversationTitle.ts
│   │   ├── Message.ts
│   │   ├── MessageId.ts
│   │   ├── MessageRole.ts
│   │   ├── MessageContent.ts
│   │   ├── Citation.ts
│   │   ├── errors.ts
│   │   └── events.ts
│   └── shared/
│       ├── DateTime.ts
│       ├── Result.ts
│       └── DomainEvent.ts
├── application/
│   ├── user/
│   │   ├── RegisterUserUseCase.ts
│   │   ├── LoginUserUseCase.ts
│   │   └── ports.ts
│   ├── document/
│   │   ├── UploadDocumentUseCase.ts
│   │   ├── GetDocumentsUseCase.ts
│   │   ├── GetDocumentUseCase.ts
│   │   ├── DeleteDocumentUseCase.ts
│   │   └── ports.ts
│   ├── conversation/
│   │   ├── CreateConversationUseCase.ts
│   │   ├── GetConversationsUseCase.ts
│   │   ├── GetConversationUseCase.ts
│   │   ├── SendMessageUseCase.ts
│   │   └── ports.ts
│   ├── content/
│   │   ├── GenerateSummaryUseCase.ts
│   │   ├── GenerateMindMapUseCase.ts
│   │   └── ports.ts
│   └── ports/
│       └── DomainEventPublisher.ts
├── adapters/
│   ├── http/
│   │   ├── controllers/
│   │   │   ├── AuthController.ts
│   │   │   ├── DocumentController.ts
│   │   │   ├── ConversationController.ts
│   │   │   └── ContentController.ts
│   │   ├── middlewares/
│   │   │   └── AuthMiddleware.ts
│   │   └── routes.ts
│   ├── persistence/
│   │   ├── UserRepositoryImpl.ts
│   │   ├── DocumentRepositoryImpl.ts
│   │   ├── ConversationRepositoryImpl.ts
│   │   └── MessageRepositoryImpl.ts
│   ├── external/
│   │   ├── TokenGeneratorImpl.ts
│   │   ├── FileStorageImpl.ts
│   │   ├── ContentExtractorImpl.ts
│   │   ├── AIServiceImpl.ts
│   │   └── ContentGeneratorImpl.ts
│   └── event/
│       └── DomainEventPublisherImpl.ts
├── infrastructure/
│   ├── database/
│   │   └── connection.ts
│   ├── server/
│   │   └── index.ts
│   └── container/
│       └── dependencies.ts
└── main.ts
```

## 8. 依赖规则验证

| 层级 | 允许导入 | 禁止导入 |
|------|----------|----------|
| domain/ | 仅 domain/shared | application/, adapters/, infrastructure/ |
| application/ | domain/ | adapters/, infrastructure/ |
| adapters/ | domain/, application/ | infrastructure/ |
| infrastructure/ | domain/, application/, adapters/ | 无 |

## 9. 部署与集成

### 9.1 依赖注入容器

```typescript
// infrastructure/container/dependencies.ts
const container = {
  // 用户上下文
  userRepository: new UserRepositoryImpl(database),
  tokenGenerator: new TokenGeneratorImpl(jwtSecret),
  
  // 文档上下文
  documentRepository: new DocumentRepositoryImpl(database),
  fileStorage: new FileStorageImpl(storageConfig),
  contentExtractor: new ContentExtractorImpl(),
  
  // 对话上下文
  conversationRepository: new ConversationRepositoryImpl(database),
  messageRepository: new MessageRepositoryImpl(database),
  aiService: new AIServiceImpl(aiConfig),
  
  // 内容生成上下文
  contentGenerator: new ContentGeneratorImpl(aiConfig),
  
  // 事件发布
  eventPublisher: new DomainEventPublisherImpl(),
  
  // 用例
  registerUserUseCase: new RegisterUserUseCase(
    container.userRepository,
    container.eventPublisher
  ),
  // ... 其他用例
}
```

### 9.2 HTTP 层集成

```typescript
// adapters/http/controllers/AuthController.ts
class AuthController {
  constructor(private readonly registerUserUseCase: RegisterUserUseCase) {}

  async register(req: Request, res: Response) {
    const result = await this.registerUserUseCase.execute({
      email: req.body.email,
      password: req.body.password,
      name: req.body.name
    })

    if (result.isErr()) {
      return res.status(400).json({ error: result.error._tag })
    }

    res.status(201).json(result.value)
  }
}
```
