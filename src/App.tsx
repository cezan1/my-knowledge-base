import { useState, useEffect } from 'react'
import SourcesPanel from './components/SourcesPanel'
import ChatPanel from './components/ChatPanel'
import StudioPanel from './components/StudioPanel'
import ConversationsPanel from './components/ConversationsPanel'
import AuthModal from './components/AuthModal'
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

const mockConversations: Conversation[] = [
  {
    id: 'conv-1',
    title: '测试对话1',
    modelName: '',
    createdAt: new Date().toISOString(),
    messages: [
      { id: 'm1', role: 'user', content: '你好', citations: [] },
      { id: 'm2', role: 'assistant', content: '您好！我是您的AI助手。', citations: [] },
    ],
  },
  {
    id: 'conv-2',
    title: '测试对话2',
    modelName: '',
    createdAt: new Date(Date.now() - 86400000).toISOString(),
    messages: [
      { id: 'm3', role: 'user', content: '什么是人工智能？', citations: [] },
      { id: 'm4', role: 'assistant', content: '人工智能是计算机科学的一个分支...', citations: [] },
    ],
  },
  {
    id: 'conv-3',
    title: '测试对话3',
    modelName: '',
    createdAt: new Date(Date.now() - 172800000).toISOString(),
    messages: [],
  },
]

function App() {
  const [sources, setSources] = useState<Source[]>([])
  const [messages, setMessages] = useState<Message[]>(initialMessages)
  const [conversations, setConversations] = useState<Conversation[]>([])
  const useMockData = false
  const [selectedSource, setSelectedSource] = useState<string | null>(null)
  const [searchQuery, setSearchQuery] = useState('')

  const [isAuthModalOpen, setIsAuthModalOpen] = useState(false)
  const [currentUser, setCurrentUser] = useState<User | null>(null)
  const [showLoginWarning, setShowLoginWarning] = useState(false)
  const [loginWarningMessage, setLoginWarningMessage] = useState('')
  const [selectedConversation, setSelectedConversation] = useState<string | null>(null)
  const [models, setModels] = useState<string[]>([])

  useEffect(() => {
    console.log('[DEBUG] App initialized')
    const token = localStorage.getItem('token')
    const userStr = localStorage.getItem('user')
    console.log('[DEBUG] Token from localStorage:', token ? 'exists' : 'null')
    console.log('[DEBUG] User from localStorage:', userStr ? 'exists' : 'null')

    if (token && userStr) {
      try {
        const user = JSON.parse(userStr) as User
        console.log('[DEBUG] Parsed user:', user)
        setCurrentUser(user)
        if (useMockData) {
          console.log('[DEBUG] Using mock data')
          const savedConversations = localStorage.getItem('mock_conversations')
          if (savedConversations) {
            console.log('[DEBUG] Loading conversations from localStorage')
            setConversations(JSON.parse(savedConversations))
          } else {
            console.log('[DEBUG] Using default mock conversations')
            setConversations(mockConversations)
            localStorage.setItem('mock_conversations', JSON.stringify(mockConversations))
          }
        } else {
          console.log('[DEBUG] Loading data from API')
          loadDocuments()
          loadConversations()
          loadModels()
        }
      } catch (e) {
        console.error('[DEBUG] Failed to parse user:', e)
        localStorage.removeItem('token')
        localStorage.removeItem('user')
      }
    } else {
      console.log('[DEBUG] No token or user found in localStorage')
    }
  }, [])

  const loadDocuments = async () => {
    try {
      const response = await documentApi.list()
      if (response.success && response.data) {
        const documentSources: Source[] = response.data.map(doc => ({
          id: doc.id,
          name: doc.name,
          type: doc.type,
          size: formatFileSize(doc.size),
          date: formatDate(doc.createdAt),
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
        console.log('[DEBUG] Loaded conversations:', response.data)
        setConversations(response.data)
        if (response.data.length > 0 && !selectedConversation) {
          const lastConversation = response.data[0]
          setSelectedConversation(lastConversation.id)
          handleSelectConversation(lastConversation.id)
        }
      } else {
        console.log('[DEBUG] Load conversations failed:', response)
      }
    } catch (error) {
      console.error('Failed to load conversations:', error)
      console.log('[DEBUG] Using mock conversations due to API failure')
      setConversations(mockConversations)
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
    if (useMockData) {
      const newConversation: Conversation = {
        id: 'conv-' + Date.now(),
        title,
        modelName,
        createdAt: new Date().toISOString(),
        messages: [],
      }
      const updatedConversations = [newConversation, ...conversations]
      setConversations(updatedConversations)
      localStorage.setItem('mock_conversations', JSON.stringify(updatedConversations))
      setSelectedConversation(newConversation.id)
      setMessages([])
      return
    }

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

    if (useMockData) {
      const conversation = conversations.find(c => c.id === conversationId)
      if (conversation) {
        setMessages(conversation.messages.length > 0 ? conversation.messages : initialMessages)
      }
      return
    }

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
    if (useMockData) {
      setConversations(prev => prev.filter(c => c.id !== conversationId))
      if (selectedConversation === conversationId) {
        setSelectedConversation(null)
        setMessages(initialMessages)
      }
      return
    }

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
      setConversations(prev => prev.filter(c => c.id !== conversationId))
      if (selectedConversation === conversationId) {
        setSelectedConversation(null)
        setMessages(initialMessages)
      }
    }
  }

  const handleUpdateConversationTitle = async (conversationId: string, title: string) => {
    if (useMockData) {
      setConversations(prev => prev.map(c =>
        c.id === conversationId ? { ...c, title } : c
      ))
      return
    }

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

  const formatFileSize = (bytes: number): string => {
    if (bytes < 1024) return bytes + ' B'
    if (bytes < 1024 * 1024) return (bytes / 1024).toFixed(1) + ' KB'
    return (bytes / (1024 * 1024)).toFixed(1) + ' MB'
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

  const handleSendMessage = async (content: string, conversationId?: string) => {
    if (!currentUser) {
      requireLogin('发送消息')
      return
    }

    const newMessage: Message = {
      id: String(Date.now()),
      role: 'user',
      content,
      citations: [],
    }

    const thinkingMessage: Message = {
      id: 'thinking-' + Date.now(),
      role: 'assistant',
      content: '',
      citations: [],
      isThinking: true,
    }

    setMessages(prev => [...prev, newMessage, thinkingMessage])

    try {
      const response = await conversationApi.sendMessage(conversationId || '', content)
      if (response.success && response.data) {
        const data = response.data
        setMessages(prev => prev.map(msg => {
          if (msg.id === thinkingMessage.id) {
            return {
              id: String(Date.now() + 1),
              role: 'assistant' as const,
              content: data.assistantContent,
              citations: [],
              isThinking: false,
            }
          }
          return msg
        }))

        if (data.conversationId) {
          setSelectedConversation(data.conversationId)
          loadConversations()
        }
      } else {
        const responseMessage: Message = {
          id: String(Date.now() + 1),
          role: 'assistant',
          content: `这是关于"${content}"的回答。根据您上传的资料，我为您整理了相关内容...\n\n提示：当前回答未引用任何文档，如需引用特定资料，请上传文档后重试。`,
          citations: [],
        }
        setMessages(prev => [...prev, responseMessage])
      }
    } catch (error) {
      console.error('Failed to send message:', error)
      const responseMessage: Message = {
        id: String(Date.now() + 1),
        role: 'assistant',
        content: `这是关于"${content}"的回答。根据您上传的资料，我为您整理了相关内容...\n\n提示：当前回答未引用任何文档，如需引用特定资料，请上传文档后重试。`,
        citations: [],
      }
      setMessages(prev => [...prev, responseMessage])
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
          size: formatFileSize(response.data.size),
          date: formatDate(response.data.createdAt),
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
        size: formatFileSize(file.size),
        date: new Date().toISOString().split('T')[0],
      }
      setSources([...sources, newSource])
    }
  }

  const getMimeType = (type: string): string => {
    const mimeTypes: Record<string, string> = {
      pdf: 'application/pdf',
      markdown: 'text/markdown',
      md: 'text/markdown',
      docx: 'application/vnd.openxmlformats-officedocument.wordprocessingml.document',
      txt: 'text/plain',
    }
    return mimeTypes[type] || 'application/octet-stream'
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
    setMessages(initialMessages)
  }

  return (
    <div className="h-screen flex flex-col bg-gray-50">
      <header className="h-14 bg-white border-b border-gray-200 flex items-center px-4 justify-between shadow-sm">
        <div className="flex items-center gap-3">
          <img src="/mkb_logo.png" alt="Logo" className="w-8 h-8 rounded-lg object-contain" />
          <h1 className="text-lg font-semibold text-gray-800">MY KNOWLEDGE BASE</h1>
        </div>
        <div className="flex items-center gap-4">
          {currentUser ? (
            <div className="flex items-center gap-3">
              <span className="text-sm text-gray-600 leading-none">{currentUser.name}</span>
              <div className="w-8 h-8 bg-gradient-to-br from-blue-500 to-purple-500 rounded-full flex items-center justify-center flex-shrink-0">
                <span className="text-white font-medium text-sm leading-none">{currentUser.name.charAt(0)}</span>
              </div>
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

      <div className="flex-1 flex overflow-hidden">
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
          selectedSource={selectedSource}
          isLoggedIn={!!currentUser}
          onLoginClick={() => setIsAuthModalOpen(true)}
          conversationId={selectedConversation || ''}
          currentUser={currentUser}
          conversationTitle={conversations.find(c => c.id === selectedConversation)?.title || '对话'}
          conversationModel={conversations.find(c => c.id === selectedConversation)?.modelName || ''}
          onUpdateTitle={handleUpdateConversationTitle}
        />

        <div className="w-72 bg-white border-l border-gray-200 flex flex-col overflow-hidden">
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

      <AuthModal
        isOpen={isAuthModalOpen}
        onClose={() => setIsAuthModalOpen(false)}
        onLogin={handleLogin}
      />
    </div>
  )
}

export default App
