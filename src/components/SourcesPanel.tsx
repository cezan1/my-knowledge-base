import { useState, useRef, useEffect } from 'react'
import { Source } from '../types'

interface SourcesPanelProps {
  sources: Source[]
  selectedSource: string | null
  onSelectSource: (id: string | null) => void
  onAddSource: (file: File) => void
  onDeleteSource: (id: string) => void
  searchQuery: string
  onSearchChange: (query: string) => void
  isLoggedIn: boolean
  onLoginClick: () => void
}

function SourcesPanel({
  sources,
  selectedSource,
  onSelectSource,
  onAddSource,
  onDeleteSource,
  searchQuery,
  onSearchChange,
  isLoggedIn,
  onLoginClick,
}: SourcesPanelProps) {
  const [isDragging, setIsDragging] = useState(false)
  const [showUploadArea, setShowUploadArea] = useState(false)
  const [showAddTooltip, setShowAddTooltip] = useState(false)
  const fileInputRef = useRef<HTMLInputElement>(null)

  const handleDrop = (e: React.DragEvent) => {
    e.preventDefault()
    setIsDragging(false)
    setShowUploadArea(false)

    const files = e.dataTransfer.files
    if (files && files.length > 0) {
      Array.from(files).forEach(file => {
        onAddSource(file)
      })
    }
  }

  const handleDragOver = (e: React.DragEvent) => {
    e.preventDefault()
    setIsDragging(true)
  }

  const handleDragLeave = () => {
    setIsDragging(false)
  }

  const handleFileSelect = (e: React.ChangeEvent<HTMLInputElement>) => {
    const files = e.target.files
    if (files && files.length > 0) {
      Array.from(files).forEach(file => {
        onAddSource(file)
      })
      e.target.value = ''
    }
    setShowUploadArea(false)
  }

  const handleAddClick = () => {
    if (isLoggedIn) {
      setShowUploadArea(!showUploadArea)
    }
  }

  const getFileIcon = (type: string) => {
    const icons: Record<string, string> = {
      pdf: '📕',
      markdown: '📝',
      md: '📝',
      docx: '📘',
      txt: '📄',
    }
    return icons[type] || '📄'
  }

  useEffect(() => {
    const handleGlobalDrop = (e: DragEvent) => {
      e.preventDefault()
    }
    const handleGlobalDragOver = (e: DragEvent) => {
      e.preventDefault()
    }

    document.addEventListener('drop', handleGlobalDrop)
    document.addEventListener('dragover', handleGlobalDragOver)

    return () => {
      document.removeEventListener('drop', handleGlobalDrop)
      document.removeEventListener('dragover', handleGlobalDragOver)
    }
  }, [])

  return (
    <div 
      className="h-full flex flex-col"
      onDrop={handleDrop}
      onDragOver={handleDragOver}
      onDragLeave={handleDragLeave}
    >
      <div className="p-4 border-b border-gray-200 flex-shrink-0">
        <div className="flex items-center justify-between mb-3">
          <h2 className="font-semibold text-gray-800">来源</h2>
          <div className="relative">
            <button
              onClick={handleAddClick}
              onMouseEnter={() => !isLoggedIn && setShowAddTooltip(true)}
              onMouseLeave={() => setShowAddTooltip(false)}
              disabled={!isLoggedIn}
              className={`w-8 h-8 rounded-full flex items-center justify-center transition-colors ${
                isLoggedIn
                  ? 'bg-primary-500 text-white hover:bg-primary-600'
                  : 'bg-gray-200 text-gray-400 cursor-not-allowed'
              }`}
            >
              +
            </button>
            {showAddTooltip && (
              <div className="absolute right-full mr-2 top-1/2 -translate-y-1/2 bg-gray-800 text-white text-xs px-2 py-1 rounded-lg whitespace-nowrap z-10">
                请先登录
              </div>
            )}
          </div>
        </div>
        <div className="relative">
          <input
            type="text"
            placeholder="搜索来源..."
            value={searchQuery}
            onChange={(e) => onSearchChange(e.target.value)}
            className="w-full px-3 py-2 pl-10 text-sm border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-primary-500 focus:border-transparent"
          />
          <span className="absolute left-3 top-1/2 -translate-y-1/2 text-gray-400">🔍</span>
        </div>
        {showUploadArea && isLoggedIn && (
          <div 
            className={`mt-3 p-4 border-2 border-dashed rounded-lg transition-colors text-center ${
              isDragging 
                ? 'border-primary-500 bg-primary-50' 
                : 'border-gray-300 hover:border-primary-400'
            }`}
          >
            <input
              ref={fileInputRef}
              type="file"
              multiple
              accept=".pdf,.md,.docx,.txt"
              onChange={handleFileSelect}
              className="hidden"
            />
            <div className="text-3xl mb-2">📁</div>
            <p className="text-sm text-gray-600 mb-2">
              {isDragging ? '释放以上传文件' : '拖拽文件到此处或点击选择文件'}
            </p>
            <button
              onClick={() => fileInputRef.current?.click()}
              className="px-4 py-2 text-sm bg-primary-500 text-white rounded-lg hover:bg-primary-600 transition-colors"
            >
              选择文件
            </button>
            <p className="text-xs text-gray-400 mt-2">
              支持 PDF, Markdown, Word, Text 格式
            </p>
            <button
              onClick={() => setShowUploadArea(false)}
              className="mt-2 text-xs text-gray-500 hover:text-gray-700"
            >
              取消
            </button>
          </div>
        )}
      </div>

      <div className="flex-1 overflow-y-auto p-2">
        {sources.length === 0 ? (
          <div className="text-center py-6 text-gray-400">
            <div className="text-4xl mb-2">📚</div>
            <p>暂无来源</p>
            {isLoggedIn ? (
              <p className="text-sm">点击右上角 + 添加文档</p>
            ) : (
              <button
                onClick={onLoginClick}
                className="text-sm text-primary-500 hover:text-primary-600 underline cursor-pointer"
              >
                请登录后添加文档
              </button>
            )}
          </div>
        ) : (
          sources.map((source) => (
            <div
              key={source.id}
              className={`flex items-center gap-3 p-2 rounded-lg cursor-pointer transition-colors ${
                selectedSource === source.id
                  ? 'bg-primary-50 border border-primary-200'
                  : 'hover:bg-gray-50'
              }`}
              onClick={() => onSelectSource(source.id)}
            >
              <span className="text-xl">{getFileIcon(source.type)}</span>
              <div className="flex-1 min-w-0">
                <p className="text-sm font-medium text-gray-800 truncate">
                  {source.name}
                </p>
                <p className="text-xs text-gray-500">
                  {source.size} • {source.date}
                </p>
              </div>
              {isLoggedIn && (
                <button
                  onClick={(e) => {
                    e.stopPropagation()
                    onDeleteSource(source.id)
                  }}
                  className="p-1 text-gray-400 hover:text-red-500 transition-colors"
                >
                  ✕
                </button>
              )}
            </div>
          ))
        )}
      </div>
    </div>
  )
}

export default SourcesPanel