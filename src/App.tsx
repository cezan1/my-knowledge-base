import { useState, useEffect } from 'react'
import SourcesPanel from './components/SourcesPanel'
import ChatPanel from './components/ChatPanel'
import StudioPanel from './components/StudioPanel'
import ConversationsPanel from './components/ConversationsPanel'
import AuthModal from './components/AuthModal'
import ProfileModal from './components/ProfileModal'
import { Source, Message, Tool, User, Conversation } from './types'
import { documentApi, conversationApi, configApi } from './services/api'

const initialMessages: Message[] = [
  {
    id: '1',
    role: 'assistant',
    content: '您好！欢迎使用您的个人知识库。我是您的 AI 研究助手，我可以帮助您：\n\n• 总结文档内容\n• 回答关于您资料的问题\n• 生成思维导图和报告\n• 创建学习闪卡\n\n请问您想从哪里开始？',
    citations: [],
  },
]

const studioTools: Tool[] = [
  { id: '1', name: '语音摘要', icon: '🎙️', description: '将资料转换为播客' },
  { id: '2', name: '视频摘要', icon: '🎬', description: '生成幻灯片视频' },
  { id: '3', name: '思维导图', icon: '🧠', description: '可视化概念关系' },
  { id: '4', name: '研究报告', icon: '📝', description: '生成结构化报告' },
  { id: '5', name: '学习闪卡', icon: '📚', description: '创建测验题目' },
  { id: '6', name: 'FAQ生成', icon: '❓', description: '自动生成问答' },
]

function App() {
  const [sources, setSources] = useState<Source[]>([])
  const [messages, setMessages] = useState<Message[]>(initialMessages)
  const [conversations, setConversations] = useState<Conversation[]>([])
  const [selectedSource, setSelectedSource] = useState<string | null>(null)
  const [searchQuery, setSearchQuery] = useState('')

  const [isAuthModalOpen, setIsAuthModalOpen] = useState(false)
  const [isProfileModalOpen, setIsProfileModalOpen] = useState(false)
  const [currentUser, setCurrentUser] = useState<User | null>(null)
  const [showLoginWarning, setShowLoginWarning] = useState(false)
  const [loginWarningMessage, setLoginWarningMessage] = useState('')
  const [selectedConversation, setSelectedConversation] = useState<string | null>(null)
  const [models, setModels] = useState<string[]>([])
  const [sidebarWidth, setSidebarWidth] = useState(450)
  const [isDragging, setIsDragging] = useState(false)
  const [showSessionExpiredModal, setShowSessionExpiredModal] = useState(false)

  const handleMouseMove = (e: MouseEvent) => {
    if (!isDragging) return
    const container = document.querySelector('.app-container')
    if (!container) return

    const containerRect = container.getBoundingClientRect()
    const newWidth = containerRect.width - e.clientX

    setSidebarWidth(Math.min(Math.max(newWidth, 200), 1000))
  }

  const handleMouseUp = () => {
    setIsDragging(false)
  }

  useEffect(() => {
    if (isDragging) {
      document.addEventListener('mousemove', handleMouseMove)
      document.addEventListener('mouseup', handleMouseUp)
    }

    return () => {
      document.removeEventListener('mousemove', handleMouseMove)
      document.removeEventListener('mouseup', handleMouseUp)
    }
  }, [isDragging])

  useEffect(() => {
    localStorage.removeItem('mock_conversations')

    const token = localStorage.getItem('token')
    const userStr = localStorage.getItem('user')

    if (token && userStr) {
      try {
        const user = JSON.parse(userStr) as User
        setCurrentUser(user)
        validateTokenAndLoadData()
      } catch {
        localStorage.removeItem('token')
        localStorage.removeItem('user')
      }
    }
  }, [])

  const validateTokenAndLoadData = async () => {
    try {
      const response = await conversationApi.list()
      if (response.success && response.data) {
        setConversations(response.data)
        loadDocuments()
        loadModels()
        if (response.data.length > 0 && !selectedConversation) {
          const lastConversation = response.data[0]
          setSelectedConversation(lastConversation.id)
          handleSelectConversation(lastConversation.id)
        }
      } else {
        if (response.error === 'invalid or expired token' ||
          response.error === 'authorization header is required') {
          showSessionExpired()
        } else {
          setConversations([])
          loadDocuments()
          loadModels()
        }
      }
    } catch {
      setConversations([])
    }
    loadDocuments()
    loadModels()
  }

  const showSessionExpired = () => {
    localStorage.removeItem('token')
    localStorage.removeItem('user')
    setCurrentUser(null)
    setConversations([])
    setShowSessionExpiredModal(true)
  }

  const loadDocuments = async () => {
    try {
      const response = await documentApi.list()
      if (response.success && response.data) {
        const documentSources: Source[] = response.data.map(doc => ({
          id: doc.id,
          name: doc.name,
          type: doc.type,
          size: doc.size,
          date: formatDate(doc.createdAt),
          content: doc.content || '',
          source: 'upload',
          status: 'completed',
          chunkCount: doc.chunkCount,
          tokenCount: doc.tokenCount,
        }))
        setSources(documentSources)
      }
    } catch (error) {
      console.error('Failed to load documents:', error)
    }
  }

  const loadConversations = async () => {
    try {
      const response = await conversationApi.list()
      if (response.success && response.data) {
        setConversations(response.data)
        if (response.data.length > 0 && !selectedConversation) {
          const lastConversation = response.data[0]
          setSelectedConversation(lastConversation.id)
          handleSelectConversation(lastConversation.id)
        }
      } else {
        if (response.error === 'invalid or expired token' ||
          response.error === 'authorization header is required') {
          showSessionExpired()
        }
      }
    } catch {
      setConversations([])
    }
  }

  const loadModels = async () => {
    try {
      const response = await configApi.getValue('ai_models')
      if (response.success && response.data) {
        try {
          const modelList = JSON.parse(response.data) as string[]
          if (modelList && modelList.length > 0) {
            setModels(modelList)
          } else {
            setModels(['请检查配置'])
          }
        } catch {
          console.error('Failed to parse models config')
          setModels(['请检查配置'])
        }
      } else {
        setModels(['请检查配置'])
      }
    } catch (error) {
      console.error('Failed to load models:', error)
      setModels(['请检查配置'])
    }
  }

  const handleCreateConversation = async (title: string, modelName: string) => {
    try {
      const response = await conversationApi.create(title, modelName)
      if (response.success && response.data) {
        const newConversation = response.data as Conversation
        setConversations(prev => [newConversation, ...prev])
        setSelectedConversation(response.data.id)
        setMessages([])
      }
    } catch (error) {
      console.error('Failed to create conversation:', error)
    }
  }

  const handleSelectConversation = async (conversationId: string | null) => {
    if (!conversationId) return

    setSelectedConversation(conversationId)

    try {
      const response = await conversationApi.get(conversationId)
      if (response.success && response.data) {
        setMessages(response.data.messages)
      }
    } catch (error) {
      console.error('Failed to load conversation:', error)
    }
  }

  const handleDeleteConversation = async (conversationId: string) => {
    try {
      const response = await conversationApi.delete(conversationId)
      if (response.success) {
        setConversations(prev => prev.filter(c => c.id !== conversationId))
        if (selectedConversation === conversationId) {
          setSelectedConversation(null)
          setMessages(initialMessages)
        }
      }
    } catch (error) {
      console.error('Failed to delete conversation:', error)
    }
  }

  const handleUpdateConversationTitle = async (conversationId: string, title: string) => {
    try {
      const response = await conversationApi.updateTitle(conversationId, title)
      if (response.success) {
        setConversations(prev => prev.map(c =>
          c.id === conversationId ? { ...c, title } : c
        ))
      }
    } catch (error) {
      console.error('Failed to update conversation title:', error)
    }
  }

  const formatDate = (dateStr: string): string => {
    const date = new Date(dateStr)
    return date.toISOString().split('T')[0]
  }

  const filteredSources = sources.filter(source =>
    source.name.toLowerCase().includes(searchQuery.toLowerCase())
  )

  const requireLogin = (action: string) => {
    setLoginWarningMessage(`请先登录以${action}`)
    setShowLoginWarning(true)
    setTimeout(() => setShowLoginWarning(false), 3000)
    setIsAuthModalOpen(true)
  }

  const handleSendMessage = async (content: string, conversationId?: string, documentIds?: string[]) => {
    if (!currentUser) {
      requireLogin('发送消息')
      return
    }

    let targetConversationId = conversationId
    if (!targetConversationId) {
      try {
        const createResponse = await conversationApi.create('新对话', '')
        if (createResponse.success && createResponse.data) {
          targetConversationId = createResponse.data.id
          setSelectedConversation(targetConversationId || null)
          setMessages([])
        } else {
          return
        }
      } catch {
        return
      }
    }

    if (!targetConversationId) {
      return
    }

    const newMessage: Message = {
      id: String(Date.now()),
      role: 'user',
      content,
      citations: [],
    }

    const hasDocuments = documentIds && documentIds.length > 0
    const initialStatus: Message['status'] = hasDocuments ? 'searching' : 'thinking'

    const thinkingMessage: Message = {
      id: 'thinking-' + Date.now(),
      role: 'assistant',
      content: '',
      citations: [],
      isThinking: true,
      status: initialStatus,
    }

    const relatedDocs = hasDocuments
      ? documentIds.map(id => {
        const doc = sources.find(s => s.id === id)
        return { id, name: doc?.name || '未知文档' }
      })
      : []

    if (hasDocuments) {
      thinkingMessage.relatedDocuments = relatedDocs
    }

    setMessages(prev => [...prev, newMessage, thinkingMessage])

    const updateThinkingStatus = (status: Message['status'], additionalContent?: string) => {
      setMessages(prev => prev.map(msg => {
        if (msg.id === thinkingMessage.id) {
          return {
            ...msg,
            status,
            content: additionalContent !== undefined ? additionalContent : msg.content,
          }
        }
        return msg
      }))
    }

    const typewriterEffect = (fullText: string, onChar?: (char: string) => void) => {
      return new Promise<void>((resolve) => {
        let currentIndex = 0
        const chars = fullText.split('')

        const typeChar = () => {
          if (currentIndex < chars.length) {
            const char = chars[currentIndex]
            currentIndex++

            setMessages(prev => prev.map(msg => {
              if (msg.id === thinkingMessage.id) {
                return {
                  ...msg,
                  content: prev.find(m => m.id === thinkingMessage.id)?.content + char || char,
                }
              }
              return msg
            }))

            if (onChar) onChar(char)
            setTimeout(typeChar, 15 + Math.random() * 20)
          } else {
            resolve()
          }
        }

        typeChar()
      })
    }

    try {
      const response = await conversationApi.sendMessage(targetConversationId, content, documentIds)
      if (response.success && response.data) {
        const data = response.data

        updateThinkingStatus('thinking', '思考中...')

        await new Promise(resolve => setTimeout(resolve, 300))

        updateThinkingStatus('answering', '')

        if (hasDocuments && data.citations && data.citations.length > 0) {
          const docsSummary = data.citations.slice(0, 3).map((cite: string) =>
            `📄 ${cite}`
          ).join('\n')

          const prefixText = `✓ 已检索到 ${data.citations.length} 个相关文档\n\n${docsSummary}\n\n`
          await typewriterEffect(prefixText + data.assistantContent)
        } else {
          await typewriterEffect(data.assistantContent)
        }

        setMessages(prev => prev.map(msg => {
          if (msg.id === thinkingMessage.id) {
            return {
              ...msg,
              status: 'done',
              isThinking: false,
              citations: data.citations || [],
            }
          }
          return msg
        }))

        if (data.conversationId) {
          setSelectedConversation(data.conversationId)
          await loadConversations().catch(() => { })
        }
      } else {
        if (response.error === 'invalid or expired token' ||
          response.error === 'authorization header is required') {
          showSessionExpired()
          return
        }
        setMessages(prev => prev.map(msg => {
          if (msg.id === thinkingMessage.id) {
            return {
              ...msg,
              status: 'done',
              isThinking: false,
              content: `发送消息失败: ${response.error || '未知错误'}`,
              citations: [],
            }
          }
          return msg
        }))
      }
    } catch (error) {
      console.error('Failed to send message:', error)
      setMessages(prev => prev.map(msg => {
        if (msg.id === thinkingMessage.id) {
          return {
            ...msg,
            status: 'done',
            isThinking: false,
            content: `发送消息失败: 网络错误或服务不可用`,
            citations: [],
          }
        }
        return msg
      }))
    }
  }

  const handleAddSource = async (file: File) => {
    if (!currentUser) {
      requireLogin('添加文档')
      return
    }

    try {
      const response = await documentApi.upload(file)
      if (response.success && response.data) {
        const newSource: Source = {
          id: response.data.id,
          name: response.data.name,
          type: response.data.type,
          size: response.data.size,
          date: formatDate(response.data.createdAt),
          content: response.data.content || '',
          source: 'upload',
          status: 'completed',
          chunkCount: response.data.chunkCount,
          tokenCount: response.data.tokenCount,
        }
        setSources([...sources, newSource])
      }
    } catch (error) {
      console.error('Failed to add document:', error)
      const extension = file.name.split('.').pop()?.toLowerCase() || 'txt'
      const newSource: Source = {
        id: String(Date.now()),
        name: file.name,
        type: extension,
        size: file.size,
        date: new Date().toISOString().split('T')[0],
        content: '',
        source: 'upload',
        status: 'completed',
      }
      setSources([...sources, newSource])
    }
  }

  const handleDeleteSource = async (id: string) => {
    if (!currentUser) {
      requireLogin('删除文档')
      return
    }

    try {
      const response = await documentApi.delete(id)
      if (response.success) {
        setSources(sources.filter(source => source.id !== id))
        if (selectedSource === id) {
          setSelectedSource(null)
        }
      }
    } catch (error) {
      console.error('Failed to delete document:', error)
      setSources(sources.filter(source => source.id !== id))
      if (selectedSource === id) {
        setSelectedSource(null)
      }
    }
  }

  const handleLogin = (user: User) => {
    setCurrentUser(user)
    loadDocuments()
    loadConversations()
  }

  const handleLogout = () => {
    localStorage.removeItem('token')
    localStorage.removeItem('user')
    setCurrentUser(null)
    setSources([])
    setMessages([])
    setSelectedConversation(null)
    setConversations([])
  }

  const handleUpdateProfile = (user: User) => {
    setCurrentUser(user)
    localStorage.setItem('user', JSON.stringify(user))
  }

  return (
    <div className="h-screen flex flex-col bg-gray-50">
      <header className="h-14 bg-white border-b border-gray-200 flex items-center px-4 justify-between shadow-sm">
        <div className="flex items-center gap-3">
          <img src="/moonrabbit.png" alt="MoonRabbit Logo" className="w-12 h-12 rounded-lg object-contain" />
          <h1 className="text-lg font-semibold text-gray-800">MOON RABBIT</h1>
        </div>
        <div className="flex items-center gap-4">
          {currentUser ? (
            <div className="flex items-center gap-3">
              <span className="text-sm text-gray-600 leading-none">{currentUser.name}</span>
              <button
                onClick={() => {
                  setIsProfileModalOpen(true)
                }}
                className="w-8 h-8 rounded-full flex items-center justify-center flex-shrink-0 overflow-hidden border-2 border-primary-100 hover:border-primary-300 transition cursor-pointer"
                title="点击编辑资料"
              >
                {currentUser.avatar ? (
                  <img
                    src={`${currentUser.avatar}?t=${Date.now()}`}
                    alt="Avatar"
                    className="w-full h-full object-cover"
                  />
                ) : (
                  <div className="w-full h-full bg-gradient-to-br from-blue-500 to-purple-500 flex items-center justify-center">
                    <span className="text-white font-medium text-sm leading-none">{currentUser.name.charAt(0)}</span>
                  </div>
                )}
              </button>
              <button
                onClick={handleLogout}
                className="text-sm text-gray-500 hover:text-red-500 transition leading-none"
              >
                退出登录
              </button>
            </div>
          ) : (
            <button
              onClick={() => setIsAuthModalOpen(true)}
              className="px-4 py-2 bg-primary-500 hover:bg-primary-600 text-white text-sm font-medium rounded-lg transition"
            >
              登录 / 注册
            </button>
          )}
        </div>
      </header>

      {showLoginWarning && (
        <div className="bg-yellow-50 border-b border-yellow-200 px-4 py-2 flex items-center gap-2">
          <span className="text-yellow-600 text-sm">⚠️ {loginWarningMessage}</span>
        </div>
      )}

      <div className="flex-1 flex overflow-hidden app-container">
        <ConversationsPanel
          conversations={conversations}
          selectedConversation={selectedConversation}
          onSelectConversation={handleSelectConversation}
          onCreateConversation={handleCreateConversation}
          onDeleteConversation={handleDeleteConversation}
          onUpdateConversationTitle={handleUpdateConversationTitle}
          isLoggedIn={!!currentUser}
          onLoginClick={() => setIsAuthModalOpen(true)}
          models={models}
        />

        <ChatPanel
          messages={messages}
          onSendMessage={handleSendMessage}
          sources={sources}
          isLoggedIn={!!currentUser}
          onLoginClick={() => setIsAuthModalOpen(true)}
          conversationId={selectedConversation || ''}
          currentUser={currentUser}
          conversationTitle={conversations.find(c => c.id === selectedConversation)?.title || '对话'}
          conversationModel={conversations.find(c => c.id === selectedConversation)?.modelName || ''}
          onUpdateTitle={handleUpdateConversationTitle}
          onAddSource={handleAddSource}
        />

        <div
          className="flex flex-col overflow-hidden"
          style={{ width: sidebarWidth }}
        >
          <div className="flex h-full">
            <div
              className={`w-1 bg-gray-200 cursor-col-resize hover:bg-primary-300 transition-colors flex-shrink-0 flex flex-col items-center justify-center group ${isDragging ? 'bg-primary-500' : ''
                }`}
              onMouseDown={() => setIsDragging(true)}
              title="拖动调整宽度"
            >
              <div className="w-1 h-12 bg-gray-400 group-hover:bg-primary-500 rounded-full transition-colors" />
            </div>

            <div className="flex-1 bg-white flex flex-col overflow-hidden">
              <div className="h-1/2 border-b border-gray-200 overflow-hidden">
                <SourcesPanel
                  sources={filteredSources}
                  selectedSource={selectedSource}
                  onSelectSource={setSelectedSource}
                  onAddSource={handleAddSource}
                  onDeleteSource={handleDeleteSource}
                  searchQuery={searchQuery}
                  onSearchChange={setSearchQuery}
                  isLoggedIn={!!currentUser}
                  onLoginClick={() => setIsAuthModalOpen(true)}
                />
              </div>
              <div className="h-1/2 overflow-hidden">
                <StudioPanel tools={studioTools} isLoggedIn={!!currentUser} onLoginClick={() => setIsAuthModalOpen(true)} showSearch />
              </div>
            </div>
          </div>
        </div>
      </div>

      <AuthModal
        isOpen={isAuthModalOpen}
        onClose={() => setIsAuthModalOpen(false)}
        onLogin={handleLogin}
      />

      {currentUser && (
        <ProfileModal
          isOpen={isProfileModalOpen}
          onClose={() => setIsProfileModalOpen(false)}
          currentUser={currentUser}
          onUpdate={handleUpdateProfile}
        />
      )}

      {showSessionExpiredModal && (
        <div className="fixed inset-0 bg-black/50 flex items-center justify-center z-50">
          <div className="bg-white rounded-2xl shadow-xl w-full max-w-sm mx-4 overflow-hidden">
            <div className="bg-gradient-to-r from-orange-400 to-orange-600 px-6 py-8">
              <div className="text-center">
                <div className="w-16 h-16 bg-white/20 rounded-full flex items-center justify-center mx-auto mb-4">
                  <span className="text-3xl">⏰</span>
                </div>
                <h2 className="text-2xl font-bold text-white">会话已过期</h2>
                <p className="text-orange-100 mt-2">您的登录会话已过期，请重新登录</p>
              </div>
            </div>
            <div className="px-6 py-6">
              <p className="text-gray-600 text-center mb-6">
                为了保护您的账户安全，长时间未操作后需要重新登录。
              </p>
              <button
                onClick={() => {
                  setShowSessionExpiredModal(false)
                  setIsAuthModalOpen(true)
                }}
                className="w-full bg-blue-500 hover:bg-blue-600 text-white font-semibold py-3 px-4 rounded-lg transition"
              >
                重新登录
              </button>
            </div>
          </div>
        </div>
      )}
    </div>
  )
}

export default App
