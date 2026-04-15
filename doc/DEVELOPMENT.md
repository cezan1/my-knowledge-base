# 个人知识库重构项目开发文档

## 项目概述

本项目基于 **Clean Architecture + Domain-Driven Design (DDD)** 模式，重构了个人知识库应用。项目采用 Go 语言编写后端服务，实现了用户认证、文档管理、AI 对话和内容生成等核心功能。

## 架构设计

### Clean Architecture 四层结构

```
┌─────────────────────────────────────────────────────────────────┐
│                      框架与驱动层 (Frameworks & Drivers)        │
│  ┌───────────────────────────────────────────────────────────┐  │
│  │  HTTP Server (Gin)  │  Database (MySQL)  │  External API  │  │
│  └───────────────────────────────────────────────────────────┘  │
└───────────────────────────▲─────────────────────────────────────┘
                            │
┌─────────────────────────────────────────────────────────────────┐
│                    接口适配器层 (Interface Adapters)            │
│  ┌───────────────────────────────────────────────────────────┐  │
│  │   Controllers   │   Repositories   │   External Services │  │
│  └───────────────────────────────────────────────────────────┘  │
└───────────────────────────▲─────────────────────────────────────┘
                            │
┌─────────────────────────────────────────────────────────────────┐
│                        用例层 (Use Cases)                      │
│  ┌───────────────────────────────────────────────────────────┐  │
│  │   RegisterUser   │   UploadDocument   │   SendMessage    │  │
│  └───────────────────────────────────────────────────────────┘  │
└───────────────────────────▲─────────────────────────────────────┘
                            │
┌─────────────────────────────────────────────────────────────────┐
│                        实体层 (Entities)                       │
│  ┌───────────────────────────────────────────────────────────┐  │
│  │     User     │    Document    │  Conversation  │ Message │  │
│  └───────────────────────────────────────────────────────────┘  │
└─────────────────────────────────────────────────────────────────┘
```

### DDD 限界上下文

| 上下文 | 核心聚合 | 主要用例 |
|--------|----------|----------|
| User | User | 用户注册、用户登录 |
| Document | Document | 文档上传、文档列表、文档删除 |
| Conversation | Conversation、Message | 创建对话、发送消息、获取对话历史 |
| Content Generation | - | 生成摘要、生成思维导图 |

## 目录结构

```
backend/
├── domain/                          # 领域层
│   ├── shared/                      # 共享基础类型
│   │   ├── result.go                # Result<T, E> 类型
│   │   ├── date_time.go             # DateTime 值对象
│   │   └── domain_event.go          # DomainEvent 接口
│   ├── user/                        # 用户上下文
│   │   ├── user_id.go               # UserId 值对象
│   │   ├── email.go                 # Email 值对象
│   │   ├── password.go              # Password/PasswordHash
│   │   ├── user_name.go             # UserName 值对象
│   │   ├── user.go                  # User 聚合根
│   │   ├── errors.go                # UserError 类型化错误
│   │   └── events.go                # UserRegistered 事件
│   ├── document/                    # 文档上下文
│   │   ├── document_id.go           # DocumentId 值对象
│   │   ├── document_name.go         # DocumentName 值对象
│   │   ├── document_type.go         # DocumentType 值对象
│   │   ├── file_size.go             # FileSize 值对象
│   │   ├── file_path.go             # FilePath 值对象
│   │   ├── document_content.go      # DocumentContent 值对象
│   │   ├── document.go              # Document 聚合根
│   │   ├── errors.go                # DocumentError 类型化错误
│   │   └── events.go                # DocumentUploaded 事件
│   └── conversation/                # 对话上下文
│       ├── conversation_id.go       # ConversationId 值对象
│       ├── conversation_title.go    # ConversationTitle 值对象
│       ├── message_id.go            # MessageId 值对象
│       ├── message_role.go          # MessageRole 枚举
│       ├── message_content.go       # MessageContent 值对象
│       ├── citation.go              # Citation 值对象
│       ├── message.go               # Message 实体
│       ├── conversation.go          # Conversation 聚合根
│       ├── errors.go                # ConversationError 类型化错误
│       └── events.go                # MessageAdded 事件
├── application/                     # 应用层
│   ├── user/                        # 用户用例
│   │   ├── ports.go                 # UserRepository, TokenGenerator
│   │   ├── register_user_use_case.go
│   │   └── login_user_use_case.go
│   ├── document/                    # 文档用例
│   │   ├── ports.go                 # DocumentRepository, FileStorage, ContentExtractor
│   │   ├── upload_document_use_case.go
│   │   ├── get_documents_use_case.go
│   │   ├── get_document_use_case.go
│   │   └── delete_document_use_case.go
│   ├── conversation/                # 对话用例
│   │   ├── ports.go                 # ConversationRepository, MessageRepository, AIService
│   │   ├── create_conversation_use_case.go
│   │   ├── get_conversations_use_case.go
│   │   ├── get_conversation_use_case.go
│   │   └── send_message_use_case.go
│   └── content/                     # 内容生作用例
│       ├── ports.go                 # ContentGenerator
│       ├── generate_summary_use_case.go
│       └── generate_mindmap_use_case.go
├── adapters/                        # 适配器层
│   ├── http/                        # HTTP 适配器
│   │   ├── controllers/             # REST API 控制器
│   │   │   ├── auth_controller.go
│   │   │   ├── document_controller.go
│   │   │   ├── conversation_controller.go
│   │   │   └── content_controller.go
│   │   ├── middleware/              # 中间件
│   │   │   └── auth_middleware.go   # JWT 认证中间件
│   │   └── routes.go                # 路由注册
│   ├── persistence/                 # 持久化适配器
│   │   ├── user_repository_impl.go
│   │   ├── document_repository_impl.go
│   │   ├── conversation_repository_impl.go
│   │   └── message_repository_impl.go
│   └── external/                    # 外部服务适配器
│       ├── token_generator_impl.go  # JWT Token 生成
│       ├── file_storage_impl.go     # 文件存储
│       ├── ai_service_impl.go       # AI 服务
│       └── content_generator_impl.go # 内容生成
├── infrastructure/                  # 基础设施层
│   ├── database/                    # 数据库连接
│   │   └── connection.go            # MySQL 连接
│   ├── server/                      # 服务器配置
│   │   └── server.go                # Gin 服务器
│   └── container/                   # 依赖注入容器
│       └── dependencies.go          # 依赖注册
├── .env                             # 环境变量配置
├── go.mod                           # Go 模块配置
└── main.go                          # 应用入口
```

## API 接口文档

### 认证接口

| 方法 | 路径 | 描述 |
|------|------|------|
| POST | `/api/auth/register` | 用户注册 |
| POST | `/api/auth/login` | 用户登录 |

**POST /api/auth/register**

请求体：
```json
{
  "email": "user@example.com",
  "password": "password123",
  "name": "John Doe"
}
```

响应体：
```json
{
  "user_id": "uuid-string",
  "email": "user@example.com",
  "name": "John Doe"
}
```

**POST /api/auth/login**

请求体：
```json
{
  "email": "user@example.com",
  "password": "password123"
}
```

响应体：
```json
{
  "token": "jwt-token",
  "user_id": "uuid-string",
  "email": "user@example.com"
}
```

### 文档接口

| 方法 | 路径 | 描述 |
|------|------|------|
| POST | `/api/documents` | 上传文档 |
| GET | `/api/documents` | 获取文档列表 |
| GET | `/api/documents/:id` | 获取文档详情 |
| DELETE | `/api/documents/:id` | 删除文档 |

### 对话接口

| 方法 | 路径 | 描述 |
|------|------|------|
| POST | `/api/conversations` | 创建对话 |
| GET | `/api/conversations` | 获取对话列表 |
| GET | `/api/conversations/:id` | 获取对话详情 |
| POST | `/api/conversations/:id/messages` | 发送消息 |

### 内容生成接口

| 方法 | 路径 | 描述 |
|------|------|------|
| POST | `/api/documents/:id/summary` | 生成文档摘要 |
| POST | `/api/documents/:id/mindmap` | 生成思维导图 |

## 领域模型详解

### User 聚合

**值对象**：
- `UserId`: 用户唯一标识
- `Email`: 用户邮箱（带格式验证）
- `Password`: 用户密码（创建时验证长度）
- `PasswordHash`: 密码哈希（使用 bcrypt）
- `UserName`: 用户名称

**行为**：
- `User.Create()`: 创建新用户
- `User.MatchesPassword()`: 验证密码

### Document 聚合

**值对象**：
- `DocumentId`: 文档唯一标识
- `DocumentName`: 文档名称
- `DocumentType`: 文档类型（pdf, md, docx, txt）
- `FileSize`: 文件大小（字节）
- `FilePath`: 文件存储路径
- `DocumentContent`: 文档内容

**行为**：
- `Document.Create()`: 创建新文档

### Conversation 聚合

**值对象**：
- `ConversationId`: 对话唯一标识
- `ConversationTitle`: 对话标题

**行为**：
- `Conversation.Create()`: 创建新对话
- `Conversation.AddMessage()`: 添加消息

### Message 实体

**值对象**：
- `MessageId`: 消息唯一标识
- `MessageRole`: 角色（user/assistant）
- `MessageContent`: 消息内容
- `Citation`: 引用来源

**行为**：
- `Message.Create()`: 创建新消息

## 类型化错误

### UserError
- `EmailAlreadyExistsError`: 邮箱已存在
- `InvalidCredentialsError`: 凭证无效
- `UserNotFoundError`: 用户不存在

### DocumentError
- `DocumentNotFoundError`: 文档不存在
- `UnsupportedFileTypeError`: 不支持的文件类型
- `FileTooLargeError`: 文件过大

### ConversationError
- `ConversationNotFoundError`: 对话不存在
- `MessageNotFoundError`: 消息不存在

## 依赖注入

依赖注入容器位于 `infrastructure/container/dependencies.go`，负责：

1. 创建所有 Repository 实现
2. 创建所有外部服务实现
3. 创建所有 Use Case（注入依赖）
4. 创建所有 Controller（注入 Use Case）
5. 注册路由

## 部署说明

### 环境要求

- Go 1.21+
- MySQL 8.0+
- Node.js 18+（前端）

### 配置步骤

1. **配置数据库**
```bash
mysql -u root -p
CREATE DATABASE knowledge_base;
source database/init.sql;
```

2. **配置环境变量**

编辑 `backend/.env`：
```env
PORT=8080
DB_HOST=localhost
DB_PORT=3306
DB_USER=root
DB_PASSWORD=your_password
DB_NAME=knowledge_base
JWT_SECRET=your_jwt_secret_key
```

3. **启动后端**
```bash
cd backend
go mod download
go run main.go
```

4. **启动前端**
```bash
cd frontend
npm install
npm run dev
```

## 测试说明

### 单元测试

```bash
cd backend
go test ./domain/...
go test ./application/...
```

### 集成测试

```bash
cd backend
go test ./adapters/...
```

## 代码规范

### Go 代码规范

1. 使用 `gofmt` 格式化代码
2. 使用 `go vet` 检查代码
3. 使用 `golint` 检查代码风格

### 命名规范

- 包名：小写，使用单数形式
- 类型名：大驼峰（PascalCase）
- 函数名：大驼峰（PascalCase）
- 变量名：小驼峰（camelCase）
- 文件名：小写，使用下划线分隔

## 扩展建议

### 添加新用例流程

1. 在 `domain/` 创建必要的值对象和聚合
2. 在 `application/` 创建 Use Case 和 Port 接口
3. 在 `adapters/` 创建 Controller 和 Repository 实现
4. 在 `infrastructure/container/` 注册依赖

### 添加新外部服务

1. 在 `application/` 定义 Port 接口
2. 在 `adapters/external/` 实现 Adapter
3. 在 `infrastructure/container/` 注册依赖

## 许可证

MIT License

---

**开发完成日期**: 2026年4月  
**版本**: v1.0.0
