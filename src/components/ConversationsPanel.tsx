import { useState, useEffect } from 'react'
import { Conversation } from '../types'

interface ConversationsPanelProps {
  conversations: Conversation[]
  selectedConversation: string | null
  onSelectConversation: (id: string | null) => void
  onCreateConversation: (title: string, modelName: string) => void
  onDeleteConversation: (id: string) => void
  onUpdateConversationTitle: (conversationId: string, title: string) => void
  isLoggedIn: boolean
  onLoginClick: () => void
  models: string[]
}

function ConversationsPanel({
  conversations,
  selectedConversation,
  onSelectConversation,
  onCreateConversation,
  onDeleteConversation,
  onUpdateConversationTitle,
  isLoggedIn,
  onLoginClick,
  models,
}: ConversationsPanelProps) {
  const [showCreateInput, setShowCreateInput] = useState(false)
  const [newTitle, setNewTitle] = useState('')
  const [selectedModel, setSelectedModel] = useState(models[0] || '')
  const [editingId, setEditingId] = useState<string | null>(null)

  useEffect(() => {
    if (models.length > 0 && selectedModel === '') {
      setSelectedModel(models[0])
    }
  }, [models])
  const [editingTitle, setEditingTitle] = useState('')
  const [showDeleteConfirm, setShowDeleteConfirm] = useState(false)
  const [deleteConversationId, setDeleteConversationId] = useState<string | null>(null)
  const [deleteConversationTitle, setDeleteConversationTitle] = useState('')

  const handleCreate = () => {
    if (newTitle.trim()) {
      onCreateConversation(newTitle.trim(), selectedModel)
      setNewTitle('')
      setShowCreateInput(false)
    }
  }

  const handleStartEdit = (conversation: Conversation) => {
    setEditingId(conversation.id)
    setEditingTitle(conversation.title)
  }

  const handleSaveEdit = (conversationId: string) => {
    if (editingTitle.trim()) {
      onUpdateConversationTitle(conversationId, editingTitle.trim())
    }
    setEditingId(null)
    setEditingTitle('')
  }

  const handleCancelEdit = () => {
    setEditingId(null)
    setEditingTitle('')
  }

  const handleShowDeleteConfirm = (conversation: Conversation) => {
    setDeleteConversationId(conversation.id)
    setDeleteConversationTitle(conversation.title)
    setShowDeleteConfirm(true)
  }

  const handleConfirmDelete = () => {
    if (deleteConversationId) {
      onDeleteConversation(deleteConversationId)
    }
    setShowDeleteConfirm(false)
    setDeleteConversationId(null)
    setDeleteConversationTitle('')
  }

  const handleCancelDelete = () => {
    setShowDeleteConfirm(false)
    setDeleteConversationId(null)
    setDeleteConversationTitle('')
  }

  const getPreview = (conversation: Conversation): string => {
    if (!conversation.messages || conversation.messages.length === 0) return '暂无消息'
    const lastMessage = conversation.messages[conversation.messages.length - 1]
    return lastMessage.content.substring(0, 50) + (lastMessage.content.length > 50 ? '...' : '')
  }

  const formatDate = (dateStr: string): string => {
    const date = new Date(dateStr)
    const now = new Date()
    const diff = now.getTime() - date.getTime()
    const days = Math.floor(diff / (1000 * 60 * 60 * 24))
    
    if (days === 0) return '今天'
    if (days === 1) return '昨天'
    if (days < 7) return `${days}天前`
    return date.toLocaleDateString('zh-CN')
  }

  return (
    <div className="w-72 bg-gray-900 text-white flex flex-col">
      <div className="p-4 border-b border-gray-700">
        <div className="flex items-center justify-between mb-3">
          <h2 className="font-semibold">对话</h2>
          <button
            onClick={() => isLoggedIn ? setShowCreateInput(!showCreateInput) : onLoginClick()}
            disabled={!isLoggedIn}
            className={`w-8 h-8 rounded-full flex items-center justify-center transition-colors ${
              isLoggedIn
                ? 'bg-primary-500 text-white hover:bg-primary-600'
                : 'bg-gray-700 text-gray-500 cursor-not-allowed'
            }`}
          >
            +
          </button>
        </div>
        
        {showCreateInput && (
          <div className="p-3 bg-gray-800 rounded-lg">
            <input
              type="text"
              value={newTitle}
              onChange={(e) => setNewTitle(e.target.value)}
              placeholder="对话标题"
              className="w-full px-3 py-2 text-sm bg-gray-700 border border-gray-600 rounded-lg text-white placeholder-gray-400 focus:outline-none focus:ring-2 focus:ring-primary-500"
              autoFocus
            />
            <select
              value={selectedModel}
              onChange={(e) => setSelectedModel(e.target.value)}
              className="w-full px-3 py-2 text-sm bg-gray-700 border border-gray-600 rounded-lg text-white focus:outline-none focus:ring-2 focus:ring-primary-500 mt-2"
            >
              {models.map((model) => (
                <option key={model} value={model}>
                  {model}
                </option>
              ))}
            </select>
            <div className="flex gap-2 mt-2">
              <button
                onClick={handleCreate}
                className="flex-1 px-3 py-2 text-sm bg-primary-500 text-white rounded-lg hover:bg-primary-600 transition-colors"
              >
                创建
              </button>
              <button
                onClick={() => setShowCreateInput(false)}
                className="px-3 py-2 text-sm border border-gray-600 rounded-lg hover:bg-gray-700 transition-colors"
              >
                取消
              </button>
            </div>
          </div>
        )}
      </div>

      <div className="flex-1 overflow-y-auto scrollbar-thin">
        <div className="p-2">
          {!isLoggedIn ? (
            <div className="text-center py-8 text-gray-500">
              <div className="text-4xl mb-2">💬</div>
              <p>请登录以开始对话</p>
              <button
                onClick={onLoginClick}
                className="mt-3 px-4 py-2 bg-primary-500 hover:bg-primary-600 text-sm font-medium rounded-lg transition-colors"
              >
                立即登录
              </button>
            </div>
          ) : conversations.length === 0 ? (
            <div className="text-center py-8 text-gray-500">
              <div className="text-4xl mb-2">💬</div>
              <p>暂无对话</p>
              <p className="text-sm">点击右上角 + 创建新对话</p>
            </div>
          ) : (
            conversations.map((conversation) => (
              <div
                key={conversation.id}
                className={`flex items-start gap-3 p-3 rounded-lg cursor-pointer transition-colors group ${
                  selectedConversation === conversation.id
                    ? 'bg-primary-500/20 border border-primary-500/50'
                    : 'hover:bg-gray-800'
                }`}
                onClick={() => onSelectConversation(conversation.id)}
              >
                <div className="w-10 h-10 rounded-full bg-gradient-to-br from-primary-500 to-purple-500 flex items-center justify-center flex-shrink-0">
                  <span className="text-sm font-medium">💬</span>
                </div>
                <div className="flex-1 min-w-0">
                  <div className="flex items-center justify-between">
                    {editingId === conversation.id ? (
                      <div className="flex items-center gap-2 flex-1">
                        <input
                          type="text"
                          value={editingTitle}
                          onChange={(e) => setEditingTitle(e.target.value)}
                          className="flex-1 px-2 py-1 text-sm bg-gray-700 border border-gray-600 rounded text-white focus:outline-none focus:ring-1 focus:ring-primary-500"
                          autoFocus
                          onKeyDown={(e) => {
                            if (e.key === 'Enter') handleSaveEdit(conversation.id)
                            if (e.key === 'Escape') handleCancelEdit()
                          }}
                        />
                        <button
                          onClick={(e) => {
                            e.stopPropagation()
                            handleSaveEdit(conversation.id)
                          }}
                          className="px-2 py-1 text-xs bg-green-600 text-white rounded hover:bg-green-700 transition-colors"
                        >
                          保存
                        </button>
                        <button
                          onClick={(e) => {
                            e.stopPropagation()
                            handleCancelEdit()
                          }}
                          className="px-2 py-1 text-xs bg-gray-600 text-white rounded hover:bg-gray-700 transition-colors"
                        >
                          取消
                        </button>
                      </div>
                    ) : (
                      <>
                        <p className="text-sm font-medium truncate">{conversation.title}</p>
                        <span className="text-xs text-gray-500">{formatDate(conversation.createdAt)}</span>
                      </>
                    )}
                  </div>
                  <p className="text-xs text-gray-400 truncate mt-1">
                    {getPreview(conversation)}
                  </p>
                </div>
                <div className="flex items-center gap-2">
                  {editingId !== conversation.id && (
                    <button
                      onClick={(e) => {
                        e.stopPropagation()
                        handleStartEdit(conversation)
                      }}
                      className="px-2 py-1 text-xs bg-gray-700 text-gray-300 hover:bg-blue-600 hover:text-white rounded transition-colors"
                      title="编辑标题"
                    >
                      编辑
                    </button>
                  )}
                  <button
                    onClick={(e) => {
                      e.stopPropagation()
                      handleShowDeleteConfirm(conversation)
                    }}
                    className="px-2 py-1 text-xs bg-gray-700 text-gray-300 hover:bg-red-600 hover:text-white rounded transition-colors"
                    title="删除对话"
                  >
                    删除
                  </button>
                </div>
              </div>
            ))
          )}
        </div>
      </div>

      {showDeleteConfirm && (
        <div className="fixed inset-0 bg-black/50 flex items-center justify-center z-50">
          <div className="bg-gray-800 rounded-lg p-6 w-80 shadow-xl">
            <h3 className="text-lg font-semibold text-white mb-2">确认删除</h3>
            <p className="text-gray-400 text-sm mb-4">
              确定要删除对话「{deleteConversationTitle}」吗？此操作不可撤销。
            </p>
            <div className="flex gap-3">
              <button
                onClick={handleCancelDelete}
                className="flex-1 px-4 py-2 text-sm border border-gray-600 rounded-lg hover:bg-gray-700 transition-colors"
              >
                取消
              </button>
              <button
                onClick={handleConfirmDelete}
                className="flex-1 px-4 py-2 text-sm bg-red-500 text-white rounded-lg hover:bg-red-600 transition-colors"
              >
                删除
              </button>
            </div>
          </div>
        </div>
      )}

      <div className="p-4 border-t border-gray-700">
        <div className="flex items-center justify-between text-xs text-gray-500">
          <span>{conversations.length} 个对话</span>
          <span className="text-primary-400 cursor-pointer hover:underline">
            管理对话
          </span>
        </div>
      </div>
    </div>
  )
}

export default ConversationsPanel