# 个人知识库重构项目实施计划

## 概述

本实施计划基于 Clean Architecture + DDD 设计文档，将项目分为四个主要阶段：

1. **领域层实现**：核心领域模型和业务逻辑
2. **应用层实现**：用例交互器和端口定义
3. **适配器层实现**：HTTP 控制器、持久化适配器、外部服务适配器
4. **基础设施层实现**：数据库连接、依赖注入、服务器启动

## 任务列表

### 第一阶段：领域层实现

- [x] 1. 创建共享基础类型
  - 实现 DateTime 值对象
  - 实现 Result 类型（成功/失败）
  - 实现 DomainEvent 接口
  - _需求: 6.1, 6.2_

- [x] 2. 实现用户上下文领域模型
  - 实现 UserId 值对象
  - 实现 Email 值对象
  - 实现 Password 和 PasswordHash 值对象
  - 实现 UserName 值对象
  - 实现 User 聚合根
  - 实现 UserError 类型化错误
  - 实现 UserRegistered 领域事件
  - _需求: 1.1, 1.2, 1.3, 1.4_

- [x] 3. 实现文档上下文领域模型
  - 实现 DocumentId 值对象
  - 实现 DocumentName 值对象
  - 实现 DocumentType 值对象
  - 实现 FileSize 和 FilePath 值对象
  - 实现 DocumentContent 值对象
  - 实现 Document 聚合根
  - 实现 DocumentError 类型化错误
  - 实现 DocumentUploaded 领域事件
  - _需求: 2.1, 2.2, 2.3, 2.4_

- [x] 4. 实现对话上下文领域模型
  - 实现 ConversationId 值对象
  - 实现 ConversationTitle 值对象
  - 实现 MessageId 值对象
  - 实现 MessageRole 枚举
  - 实现 MessageContent 值对象
  - 实现 Citation 值对象
  - 实现 Message 实体
  - 实现 Conversation 聚合根
  - 实现 ConversationError 类型化错误
  - 实现 MessageAdded 领域事件
  - _需求: 3.1, 3.2, 3.3, 3.4_

### 第二阶段：应用层实现

- [x] 5. 实现用户上下文用例
  - 定义 RegisterUserCommand 和 RegisterUserResult
  - 实现 RegisterUserUseCase
  - 定义 LoginUserCommand 和 LoginUserResult
  - 实现 LoginUserUseCase
  - 定义用户上下文端口（UserRepository, TokenGenerator）
  - _需求: 1.1, 1.2_

- [x] 6. 实现文档上下文用例
  - 定义 UploadDocumentCommand 和 UploadDocumentResult
  - 实现 UploadDocumentUseCase
  - 实现 GetDocumentsUseCase
  - 实现 GetDocumentUseCase
  - 实现 DeleteDocumentUseCase
  - 定义文档上下文端口（DocumentRepository, FileStorage, ContentExtractor）
  - _需求: 2.1, 2.2, 2.3, 2.4_

- [x] 7. 实现对话上下文用例
  - 定义 CreateConversationCommand 和 CreateConversationResult
  - 实现 CreateConversationUseCase
  - 实现 GetConversationsUseCase
  - 实现 GetConversationUseCase
  - 定义 SendMessageCommand 和 SendMessageResult
  - 实现 SendMessageUseCase
  - 定义对话上下文端口（ConversationRepository, MessageRepository, AIService）
  - _需求: 3.1, 3.2, 3.3, 3.4_

- [x] 8. 实现内容生成上下文用例
  - 定义 GenerateSummaryCommand 和 GenerateSummaryResult
  - 实现 GenerateSummaryUseCase
  - 定义 GenerateMindMapCommand 和 GenerateMindMapResult
  - 实现 GenerateMindMapUseCase
  - 定义内容生成上下文端口（ContentGenerator）
  - _需求: 4.1, 4.2_

- [x] 9. 定义通用端口
  - 定义 DomainEventPublisher 端口
  - _需求: 6.5_

### 第三阶段：适配器层实现

- [x] 10. 实现 HTTP 控制器
  - 实现 AuthController（注册、登录）
  - 实现 DocumentController（上传、列表、详情、删除）
  - 实现 ConversationController（创建、列表、详情、发送消息）
  - 实现 ContentController（生成摘要、生成思维导图）
  - _需求: 1.1, 1.2, 2.1, 2.2, 2.3, 2.4, 3.1, 3.2, 3.3, 3.4, 4.1, 4.2_

- [x] 11. 实现认证中间件
  - 实现 AuthMiddleware（JWT 验证）
  - _需求: 5.1_

- [x] 12. 实现路由配置
  - 配置公开路由（注册、登录）
  - 配置受保护路由（文档、对话、内容）
  - _需求: 所有需求_

- [x] 13. 实现持久化适配器
  - 实现 UserRepositoryImpl（MySQL）
  - 实现 DocumentRepositoryImpl（MySQL）
  - 实现 ConversationRepositoryImpl（MySQL）
  - 实现 MessageRepositoryImpl（MySQL）
  - _需求: 1.1, 1.2, 2.1, 2.2, 2.3, 2.4, 3.1, 3.2, 3.3, 3.4_

- [x] 14. 实现外部服务适配器
  - 实现 TokenGeneratorImpl（JWT）
  - 实现 FileStorageImpl（本地存储）
  - 实现 ContentExtractorImpl（文本提取）
  - 实现 AIServiceImpl（AI 服务调用）
  - 实现 ContentGeneratorImpl（内容生成）
  - _需求: 1.2, 2.1, 3.4, 4.1, 4.2_

- [x] 15. 实现事件发布适配器
  - 实现 DomainEventPublisherImpl
  - _需求: 通用_

### 第四阶段：基础设施层实现

- [x] 16. 配置数据库连接
  - 实现 MySQL 数据库连接
  - 配置数据库迁移
  - _需求: 所有需求_

- [x] 17. 配置依赖注入容器
  - 注册所有依赖项
  - 注册所有用例
  - _需求: 所有需求_

- [x] 18. 配置服务器
  - 实现 Express 服务器
  - 配置中间件（CORS、JSON 解析）
  - 配置错误处理
  - _需求: 所有需求_

### 第五阶段：测试与验证

- [ ] 19. 编写单元测试
  - 测试领域模型（User、Document、Conversation）
  - 测试用例交互器
  - _需求: 6.2_

- [ ] 20. 编写集成测试
  - 测试 HTTP 控制器
  - 测试数据库操作
  - _需求: 6.2_

- [ ] 21. 验证依赖规则
  - 确保领域层不依赖其他层
  - 确保应用层只依赖领域层
  - _需求: 6.3_

### 第六阶段：文档与部署

- [x] 22. 生成开发文档
  - 记录项目架构
  - 记录 API 接口文档
  - 记录部署步骤
  - _需求: 通用_

- [ ] 23. 配置部署脚本
  - 前端构建脚本
  - 后端构建脚本
  - Docker 配置（可选）
  - _需求: 通用_

## 任务状态说明

- `[x]` 已完成
- `[-]` 进行中
- `[ ]` 未开始
- `[!]` 任务异常

## 依赖关系图

```
用户上下文 ──┬──► 文档上下文
             ├──► 对话上下文
             └──► 内容生成上下文

领域层 ──► 应用层 ──► 适配器层 ──► 基础设施层
```
