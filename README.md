# 个人知识库 (Knowledge Base)

一个模仿 Google NotebookLM 的个人知识库应用，支持文档管理、AI 对话和内容生成。

## 技术栈

### 前端
- React 18 + TypeScript
- TailwindCSS 3
- Vite 6

### 后端
- Go 1.24.2
- Gin Framework
- MySQL 8.0+
- JWT 认证

## 功能特性

- 📚 **文档管理**: 支持 PDF、Word、Markdown、TXT 等格式上传
- 💬 **AI 对话**: 基于文档内容进行问答，附带来源引用
- 🎙️ **语音摘要**: 将文档转换为播客形式
- 🧠 **思维导图**: 可视化概念关系
- 📝 **研究报告**: 自动生成结构化报告

## 快速开始

### 🐳 Docker 一键部署（推荐）

```bash
cd my-knowledge-base
docker-compose up -d
```

### 环境配置

复制 `.env.example` 为 `.env` 并配置：

```bash
cp .env.example .env
# 编辑 .env 填入您的配置
```

访问地址：
- 前端：http://localhost:5173
- 后端 API：http://localhost:8080

### 本地开发

**环境要求**
- Node.js >= 18.x
- Go >= 1.24.2
- MySQL >= 8.0

**前端**
```bash
npm install
npm run dev
```

**后端**
```bash
cd backend
go mod download
go run main.go
```

**数据库**
```bash
mysql -u root -p
CREATE DATABASE knowledge_base;
source database/init.sql;
```

## API 接口

| 接口 | 说明 |
|------|------|
| `POST /api/auth/register` | 用户注册 |
| `POST /api/auth/login` | 用户登录 |
| `POST /api/documents/upload` | 上传文档 |
| `POST /api/documents/list` | 获取文档列表 |
| `POST /api/documents/get` | 获取文档详情 |
| `POST /api/documents/delete` | 删除文档 |
| `POST /api/conversations/create` | 创建对话 |
| `POST /api/conversations/list` | 获取对话列表 |
| `POST /api/conversations/get` | 获取对话详情 |
| `POST /api/conversations/send-message` | 发送消息 |
| `POST /api/documents/summary` | 生成摘要 |
| `POST /api/documents/mindmap` | 生成思维导图 |

## 项目结构

```
my-knowledge-base/
├── src/                    # 前端源码
├── backend/                # Go 后端
│   ├── domain/            # DDD 领域层
│   ├── application/       # 应用层（用例）
│   ├── adapters/          # 适配器层
│   ├── infrastructure/    # 基础设施层
│   └── Dockerfile
├── database/              # 数据库脚本
├── docker-compose.yml     # Docker 部署配置
├── CHANGELOG.md          # 更新日志
├── LICENSE               # MIT 许可证
└── README.md
```

## 许可证

MIT License - 详见 [LICENSE](LICENSE) 文件