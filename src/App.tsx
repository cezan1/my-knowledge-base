import { useState } from 'react'
import SourcesPanel from './components/SourcesPanel'
import ChatPanel from './components/ChatPanel'
import StudioPanel from './components/StudioPanel'
import { Source, Message, Tool } from './types'

const initialSources: Source[] = [
  { id: '1', name: 'AI 技术白皮书.pdf', type: 'pdf', size: '2.3 MB', date: '2024-01-15' },
  { id: '2', name: '机器学习入门笔记.md', type: 'markdown', size: '45 KB', date: '2024-01-14' },
  { id: '3', name: '深度学习论文综述.docx', type: 'docx', size: '1.1 MB', date: '2024-01-13' },
  { id: '4', name: 'Python 编程教程.txt', type: 'txt', size: '23 KB', date: '2024-01-12' },
]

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
  const [sources, setSources] = useState<Source[]>(initialSources)
  const [messages, setMessages] = useState<Message[]>(initialMessages)
  const [selectedSource, setSelectedSource] = useState<string | null>(null)
  const [searchQuery, setSearchQuery] = useState('')

  const filteredSources = sources.filter(source =>
    source.name.toLowerCase().includes(searchQuery.toLowerCase())
  )

  const handleSendMessage = (content: string) => {
    const newMessage: Message = {
      id: String(Date.now()),
      role: 'user',
      content,
      citations: [],
    }
    setMessages([...messages, newMessage])
    
    setTimeout(() => {
      const response: Message = {
        id: String(Date.now() + 1),
        role: 'assistant',
        content: `这是关于"${content}"的回答。根据您上传的资料，我为您整理了相关内容...\n\n引用来源：\n[1] AI 技术白皮书.pdf\n[2] 机器学习入门笔记.md`,
        citations: ['AI 技术白皮书.pdf', '机器学习入门笔记.md'],
      }
      setMessages(prev => [...prev, response])
    }, 1000)
  }

  const handleAddSource = (name: string, type: string) => {
    const newSource: Source = {
      id: String(Date.now()),
      name,
      type,
      size: Math.floor(Math.random() * 1000) + ' KB',
      date: new Date().toISOString().split('T')[0],
    }
    setSources([...sources, newSource])
  }

  const handleDeleteSource = (id: string) => {
    setSources(sources.filter(source => source.id !== id))
    if (selectedSource === id) {
      setSelectedSource(null)
    }
  }

  return (
    <div className="h-screen flex flex-col bg-gray-50">
      <header className="h-14 bg-white border-b border-gray-200 flex items-center px-4 justify-between shadow-sm">
        <div className="flex items-center gap-3">
          <div className="w-8 h-8 bg-gradient-to-br from-primary-500 to-primary-700 rounded-lg flex items-center justify-center">
            <span className="text-white font-bold text-sm">K</span>
          </div>
          <h1 className="text-lg font-semibold text-gray-800">我的知识库</h1>
        </div>
        <div className="flex items-center gap-4">
          <div className="w-8 h-8 bg-gray-200 rounded-full flex items-center justify-center">
            <span className="text-gray-600 font-medium">U</span>
          </div>
        </div>
      </header>

      <div className="flex-1 flex overflow-hidden">
        <SourcesPanel
          sources={filteredSources}
          selectedSource={selectedSource}
          onSelectSource={setSelectedSource}
          onAddSource={handleAddSource}
          onDeleteSource={handleDeleteSource}
          searchQuery={searchQuery}
          onSearchChange={setSearchQuery}
        />

        <ChatPanel
          messages={messages}
          onSendMessage={handleSendMessage}
          selectedSource={selectedSource}
        />

        <StudioPanel tools={studioTools} />
      </div>
    </div>
  )
}

export default App
