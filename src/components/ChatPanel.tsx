import { useState, useRef, useEffect } from 'react'
import { Message, User, Source } from '../types'
import DocumentSelectorModal from './DocumentSelectorModal'

interface ChatPanelProps {
  messages: Message[]
  onSendMessage: (content: string, conversationId?: string, documentIds?: string[]) => void
  sources: Source[]
  isLoggedIn: boolean
  onLoginClick: () => void
  conversationId: string
  currentUser?: User | null
  conversationTitle: string
  conversationModel: string
  onUpdateTitle: (conversationId: string, title: string) => void
  onAddSource: (file: File) => void
}

function ChatPanel({ messages, onSendMessage, sources, isLoggedIn, onLoginClick, conversationId, currentUser, conversationTitle, conversationModel, onUpdateTitle, onAddSource }: ChatPanelProps) {
  const [inputValue, setInputValue] = useState('')
  const [isSending, setIsSending] = useState(false)
  const [showMenu, setShowMenu] = useState(false)
  const [isEditing, setIsEditing] = useState(false)
  const [editTitle, setEditTitle] = useState('')
  const [isDocumentModalOpen, setIsDocumentModalOpen] = useState(false)
  const [selectedDocumentIds, setSelectedDocumentIds] = useState<string[]>([])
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
      onSendMessage(inputValue.trim(), conversationId, selectedDocumentIds.length > 0 ? selectedDocumentIds : undefined)
      setInputValue('')
      setSelectedDocumentIds([])
      setTimeout(() => setIsSending(false), 1000)
    }
  }

  const handleRemoveDocument = (documentId: string) => {
    setSelectedDocumentIds(prev => prev.filter(id => id !== documentId))
  }

  const handleClearDocuments = () => {
    setSelectedDocumentIds([])
  }

  const handleKeyDown = (e: React.KeyboardEvent) => {
    if (e.key === 'Enter' && !e.shiftKey) {
      e.preventDefault()
      handleSend()
    }
  }

  return (
    <div className="flex-1 flex flex-col bg-gray-50">
      {isLoggedIn ? (
        <>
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
                    className="w-8 h-8 rounded-full flex items-center justify-center flex-shrink-0 overflow-hidden border-2 border-primary-100"
                  >
                    {currentUser?.avatar ? (
                      <img
                        src={`${currentUser.avatar}?t=${Date.now()}`}
                        alt="User"
                        className="w-full h-full object-cover"
                      />
                    ) : (
                      <div className="w-full h-full bg-gradient-to-br from-blue-500 to-purple-500 flex items-center justify-center">
                        <span className="text-white font-medium text-sm">{currentUser?.name ? currentUser.name.charAt(0) : 'U'}</span>
                      </div>
                    )}
                  </div>
                ) : (
                  <img
                    src="/assistant.png?v=3.0"
                    alt="AI"
                    className="w-16 h-16 rounded-full flex-shrink-0 object-cover"
                  />
                )}
                <div
                  className={`max-w-[80%] ${message.role === 'user' ? 'items-end' : 'items-start'}`}
                >
                  <div
                    className={`px-4 py-2 rounded-2xl ${message.role === 'user'
                      ? 'bg-primary-500 text-white rounded-br-md'
                      : 'bg-white text-gray-800 rounded-bl-md border border-gray-200'
                      }`}
                  >
                    {message.isThinking ? (
                      <div className="flex flex-col items-start gap-2">
                        {message.status === 'searching' && (
                          <>
                            <div className="flex items-center gap-2">
                              <span className="text-sm text-blue-600">📄</span>
                              <span className="text-sm text-blue-600 font-medium">正在检索文档...</span>
                            </div>
                            {message.relatedDocuments && message.relatedDocuments.length > 0 && (
                              <div className="flex flex-wrap gap-1 mt-1">
                                {message.relatedDocuments.map((doc, idx) => (
                                  <span key={idx} className="px-2 py-0.5 text-xs bg-blue-50 text-blue-600 rounded border border-blue-200">
                                    {doc.name}
                                  </span>
                                ))}
                              </div>
                            )}
                            <div className="flex gap-1 mt-1">
                              <span className="w-2 h-2 bg-blue-400 rounded-full animate-bounce" style={{ animationDelay: '0ms' }}></span>
                              <span className="w-2 h-2 bg-blue-400 rounded-full animate-bounce" style={{ animationDelay: '150ms' }}></span>
                              <span className="w-2 h-2 bg-blue-400 rounded-full animate-bounce" style={{ animationDelay: '300ms' }}></span>
                            </div>
                          </>
                        )}
                        {message.status === 'thinking' && (
                          <>
                            <div className="flex items-center gap-2">
                              <span className="text-sm text-purple-600">💭</span>
                              <span className="text-sm text-purple-600 font-medium">思考中...</span>
                            </div>
                            {message.content && (
                              <p className="text-sm text-gray-500">{message.content}</p>
                            )}
                            <div className="flex gap-1">
                              <span className="w-2 h-2 bg-purple-400 rounded-full animate-bounce" style={{ animationDelay: '0ms' }}></span>
                              <span className="w-2 h-2 bg-purple-400 rounded-full animate-bounce" style={{ animationDelay: '150ms' }}></span>
                              <span className="w-2 h-2 bg-purple-400 rounded-full animate-bounce" style={{ animationDelay: '300ms' }}></span>
                            </div>
                          </>
                        )}
                        {message.status === 'answering' && (
                          <>
                            <div className="flex items-center gap-2 mb-1">
                              <span className="text-sm text-green-600">✍️</span>
                              <span className="text-sm text-green-600 font-medium">生成回答中...</span>
                            </div>
                            <p className="whitespace-pre-wrap text-sm">{message.content}</p>
                            <div className="flex gap-1 mt-1">
                              <span className="w-2 h-2 bg-green-400 rounded-full animate-pulse"></span>
                              <span className="w-2 h-2 bg-green-400 rounded-full animate-pulse" style={{ animationDelay: '200ms' }}></span>
                              <span className="w-2 h-2 bg-green-400 rounded-full animate-pulse" style={{ animationDelay: '400ms' }}></span>
                            </div>
                          </>
                        )}
                        {(message.status === 'idle' || !message.status) && (
                          <>
                            <div className="flex gap-1">
                              <span className="w-2 h-2 bg-gray-400 rounded-full animate-bounce" style={{ animationDelay: '0ms' }}></span>
                              <span className="w-2 h-2 bg-gray-400 rounded-full animate-bounce" style={{ animationDelay: '150ms' }}></span>
                              <span className="w-2 h-2 bg-gray-400 rounded-full animate-bounce" style={{ animationDelay: '300ms' }}></span>
                            </div>
                            <span className="text-sm text-gray-500">thinking...</span>
                          </>
                        )}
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
            {selectedDocumentIds.length > 0 && (
              <div className="mb-3 p-3 bg-primary-50 rounded-xl">
                <div className="flex items-center justify-between mb-2">
                  <span className="text-sm font-medium text-primary-700">已选择 {selectedDocumentIds.length} 个文档</span>
                  <button
                    onClick={handleClearDocuments}
                    className="text-xs text-primary-600 hover:text-primary-800 transition-colors"
                  >
                    清除全部
                  </button>
                </div>
                <div className="flex flex-wrap gap-2">
                  {selectedDocumentIds.map(docId => {
                    const doc = sources.find(s => s.id === docId)
                    return (
                      <span
                        key={docId}
                        className="inline-flex items-center gap-1 px-2 py-1 bg-white border border-primary-200 rounded-lg text-xs text-primary-700"
                      >
                        {doc?.name || '未知文档'}
                        <button
                          onClick={() => handleRemoveDocument(docId)}
                          className="hover:text-red-500 transition-colors"
                        >
                          ×
                        </button>
                      </span>
                    )
                  })}
                </div>
              </div>
            )}
            <div className="flex items-center gap-3">
              <button
                onClick={() => setIsDocumentModalOpen(true)}
                className="p-2 text-gray-500 hover:bg-gray-100 rounded-lg transition-colors"
                title="选择引用文档"
              >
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
            <div className="mt-2 flex items-center justify-center gap-4 text-xs text-gray-400">
              <span>💡 提示：输入 "总结" 获取文档摘要</span>
            </div>
          </div>

          <DocumentSelectorModal
            isOpen={isDocumentModalOpen}
            onClose={() => setIsDocumentModalOpen(false)}
            documents={sources}
            selectedIds={selectedDocumentIds}
            onSelect={setSelectedDocumentIds}
            onUpload={onAddSource}
          />
        </>
      ) : (
        <div className="flex-1 flex flex-col items-center justify-center">
          <div className="text-center py-8">
            <img
              src="/rabbit_assistant.png"
              alt="AI Assistant"
              className="w-24 h-24 mx-auto mb-4 rounded-full"
            />
            <p className="text-gray-500 mb-4">请登录以开始对话</p>
            <button
              onClick={onLoginClick}
              className="px-6 py-2 bg-primary-500 hover:bg-primary-600 text-white font-medium rounded-lg transition-colors"
            >
              立即登录
            </button>
          </div>
        </div>
      )}
    </div>
  )
}

export default ChatPanel
