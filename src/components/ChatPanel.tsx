import { useState, useRef, useEffect } from 'react'
import { Message, User } from '../types'

interface ChatPanelProps {
  messages: Message[]
  onSendMessage: (content: string, conversationId?: string) => void
  selectedSource: string | null
  isLoggedIn: boolean
  onLoginClick: () => void
  conversationId: string
  currentUser?: User | null
  conversationTitle: string
  conversationModel: string
  onUpdateTitle: (conversationId: string, title: string) => void
}

function ChatPanel({ messages, onSendMessage, selectedSource, isLoggedIn, onLoginClick, conversationId, currentUser, conversationTitle, conversationModel, onUpdateTitle }: ChatPanelProps) {
  const [inputValue, setInputValue] = useState('')
  const [isSending, setIsSending] = useState(false)
  const [showMenu, setShowMenu] = useState(false)
  const [isEditing, setIsEditing] = useState(false)
  const [editTitle, setEditTitle] = useState('')
  const messagesEndRef = useRef<HTMLDivElement>(null)
  const menuRef = useRef<HTMLDivElement>(null)

  useEffect(() => {
    messagesEndRef.current?.scrollIntoView({ behavior: 'smooth' })
  }, [messages])

  useEffect(() => {
    const handleClickOutside = (event: MouseEvent) => {
      if (menuRef.current && !menuRef.current.contains(event.target as Node)) {
        setShowMenu(false)
      }
    }
    document.addEventListener('mousedown', handleClickOutside)
    return () => document.removeEventListener('mousedown', handleClickOutside)
  }, [])

  const handleStartEdit = () => {
    setIsEditing(true)
    setEditTitle(conversationTitle)
    setShowMenu(false)
  }

  const handleSaveEdit = () => {
    if (editTitle.trim()) {
      onUpdateTitle(conversationId, editTitle.trim())
    }
    setIsEditing(false)
    setEditTitle('')
  }

  const handleCancelEdit = () => {
    setIsEditing(false)
    setEditTitle('')
  }

  const handleSend = () => {
    if (inputValue.trim() && !isSending) {
      setIsSending(true)
      onSendMessage(inputValue.trim(), conversationId)
      setInputValue('')
      setTimeout(() => setIsSending(false), 1000)
    }
  }

  const handleKeyDown = (e: React.KeyboardEvent) => {
    if (e.key === 'Enter' && !e.shiftKey) {
      e.preventDefault()
      handleSend()
    }
  }

  return (
    <div className="flex-1 flex flex-col bg-gray-50">
      <div className="p-4 bg-white border-b border-gray-200">
        <div className="flex items-center justify-between">
          <div className="flex-1">
            {isEditing ? (
              <div className="flex items-center gap-2">
                <input
                  type="text"
                  value={editTitle}
                  onChange={(e) => setEditTitle(e.target.value)}
                  className="flex-1 px-2 py-1 text-sm border border-gray-300 rounded focus:outline-none focus:ring-2 focus:ring-primary-500"
                  autoFocus
                  onKeyDown={(e) => {
                    if (e.key === 'Enter') handleSaveEdit()
                    if (e.key === 'Escape') handleCancelEdit()
                  }}
                />
                <button
                  onClick={handleSaveEdit}
                  className="p-1 text-green-500 hover:text-green-600"
                >
                  ✓
                </button>
                <button
                  onClick={handleCancelEdit}
                  className="p-1 text-gray-500 hover:text-gray-600"
                >
                  ✕
                </button>
              </div>
            ) : (
              <>
                <h2 className="font-semibold text-gray-800">{conversationTitle || '对话'}</h2>
                {conversationModel && (
                  <p className="text-xs text-gray-600 mt-1">{conversationModel}</p>
                )}
                {selectedSource && (
                  <p className="text-sm text-gray-500">
                    当前来源: {selectedSource}
                  </p>
                )}
              </>
            )}
          </div>
          <div className="flex items-center gap-2 relative" ref={menuRef}>
            <button
              onClick={() => setShowMenu(!showMenu)}
              className="p-2 text-gray-500 hover:bg-gray-100 rounded-lg transition-colors"
              title="更多选项"
            >
              ⋮
            </button>
            {showMenu && (
              <div className="absolute right-0 top-full mt-1 bg-white border border-gray-200 rounded-lg shadow-lg py-1 z-10 min-w-[120px]">
                <button
                  onClick={handleStartEdit}
                  className="w-full px-4 py-2 text-left text-sm text-gray-700 hover:bg-gray-100"
                >
                  编辑标题
                </button>
              </div>
            )}
          </div>
        </div>
      </div>

      <div className="flex-1 overflow-y-auto p-4 space-y-4 scrollbar-thin">
        {messages.map((message) => (
          <div
            key={message.id}
            className={`flex gap-3 ${message.role === 'user' ? 'flex-row-reverse' : ''}`}
          >
            {message.role === 'user' ? (
              <div
                className="w-8 h-8 bg-gradient-to-br from-blue-500 to-purple-500 rounded-full flex items-center justify-center flex-shrink-0"
              >
                <span className="text-white font-medium text-sm">{currentUser?.name ? currentUser.name.charAt(0) : 'U'}</span>
              </div>
            ) : (
              <img
                src="/assistant.png?v=3.0"
                alt="AI"
                className="w-16 h-16 rounded-full flex-shrink-0 object-cover"
              />
            )}
            <div
              className={`max-w-[80%] ${message.role === 'user' ? 'items-end' : 'items-start'
                }`}
            >
              <div
                className={`px-4 py-2 rounded-2xl ${message.role === 'user'
                  ? 'bg-primary-500 text-white rounded-br-md'
                  : 'bg-white text-gray-800 rounded-bl-md border border-gray-200'
                  }`}
              >
                {message.isThinking ? (
                  <div className="flex flex-col items-start gap-2">
                    <div className="flex gap-1">
                      <span className="w-2 h-2 bg-gray-400 rounded-full animate-bounce" style={{ animationDelay: '0ms' }}></span>
                      <span className="w-2 h-2 bg-gray-400 rounded-full animate-bounce" style={{ animationDelay: '150ms' }}></span>
                      <span className="w-2 h-2 bg-gray-400 rounded-full animate-bounce" style={{ animationDelay: '300ms' }}></span>
                    </div>
                    <span className="text-sm text-gray-500">thinking...</span>
                  </div>
                ) : (
                  <>
                    <p className="whitespace-pre-wrap text-sm">{message.role === 'assistant' ? message.content.replace(/[\r\n]*\*\*?引用来源文档名称：\*\*?[\s\S]*?$/gm, '').trim() : message.content}</p>
                    {message.role === 'assistant' && (
                      <div className="mt-2 pt-2 border-t border-gray-200">
                        <p className="text-xs text-gray-500 mb-1">引用来源: {message.citations.length > 0 ? '' : '无'}</p>
                        {message.citations.length > 0 ? (
                          message.citations.map((cite, idx) => (
                            <span
                              key={idx}
                              className="inline-block px-2 py-1 text-xs bg-gray-100 text-gray-600 rounded mr-1 mb-1"
                            >
                              {cite}
                            </span>
                          ))
                        ) : (
                          <p className="text-xs text-gray-500 mt-1">当前回答未引用任何文档，如需引用特定资料，请上传文档。</p>
                        )}
                      </div>
                    )}
                  </>
                )}
              </div>
            </div>
          </div>
        ))}
        <div ref={messagesEndRef} />
      </div>

      <div className="p-4 bg-white border-t border-gray-200">
        {!isLoggedIn ? (
          <div className="text-center py-4">
            <p className="text-sm text-gray-500">请先登录以发送消息</p>
            <button
              onClick={onLoginClick}
              className="mt-2 px-4 py-2 bg-primary-500 hover:bg-primary-600 text-white text-sm font-medium rounded-lg transition-colors"
            >
              立即登录
            </button>
          </div>
        ) : (
          <div className="flex items-center gap-3">
            <button className="p-2 text-gray-500 hover:bg-gray-100 rounded-lg transition-colors">
              📎
            </button>
            <div className="flex-1 relative">
              <textarea
                value={inputValue}
                onChange={(e) => setInputValue(e.target.value)}
                onKeyDown={handleKeyDown}
                placeholder="输入问题或指令..."
                className="w-full px-4 py-3 pr-12 text-sm border border-gray-300 rounded-xl resize-none focus:outline-none focus:ring-2 focus:ring-primary-500 focus:border-transparent"
                rows={1}
                style={{ minHeight: '44px', maxHeight: '120px' }}
              />
            </div>
            <button
              onClick={handleSend}
              disabled={!inputValue.trim() || isSending}
              className={`w-10 h-10 rounded-full flex items-center justify-center transition-colors ${inputValue.trim() && !isSending
                ? 'bg-primary-500 text-white hover:bg-primary-600'
                : 'bg-gray-100 text-gray-400 cursor-not-allowed'
                }`}
            >
              {isSending ? '⏳' : '➤'}
            </button>
          </div>
        )}
        {isLoggedIn && (
          <div className="mt-2 flex items-center justify-center gap-4 text-xs text-gray-400">
            <span>💡 提示：输入 "总结" 获取文档摘要</span>
          </div>
        )}
      </div>
    </div>
  )
}

export default ChatPanel
