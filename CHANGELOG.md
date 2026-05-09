# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [v1.0.0] - 2026-04-30

### Added

- **用户认证系统**
  - 用户注册功能（邮箱、密码、用户名、头像）
  - 用户登录功能（JWT Token 认证）
  - Token 验证和自动刷新机制
  - 会话过期处理

- **对话管理**
  - 创建新对话
  - 获取对话列表
  - 获取对话历史消息
  - 删除对话
  - 更新对话标题
  - 多对话管理（侧边栏）

- **文档管理**
  - 多格式文档上传（PDF、Word、Markdown、TXT）
  - 文档列表查看
  - 文档删除
  - 文档内容解析和索引

- **AI 对话功能**
  - 基于文档的 RAG 对话
  - 文档引用和来源标注
  - 多模型支持配置
  - 流式响应体验
  - 打字机效果

- **用户体验优化**
  - 实时状态提示（检索中、思考中、生成中）
  - 响应式布局设计
  - 用户头像和资料管理

### Changed

- **代码优化**
  - 重构 API 请求封装，统一超时和错误处理
  - 移除所有调试日志
  - 优化后端环境变量加载（只在启动时加载一次）
  - 清理冗余代码

- **性能优化**
  - API 请求超时保护（60秒）
  - 数据库连接池配置
  - 减少不必要的重新渲染

### Fixed

- 修复会话过期后数据丢失问题
- 修复对话列表不更新的问题
- 修复文档引用后对话消失的问题
- 修复数据库 schema 缺少字段问题

### Known Issues

- 向量服务（Typesense 嵌入）尚未完善
- 工作室功能（思维导图、报告生成）尚未完成

## [v0.1.0] - 2026-04-XX

### Added

- 项目初始结构搭建
- Docker 开发环境配置
- 数据库 Schema 设计
