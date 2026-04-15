import { useState } from 'react'
import { Source } from '../types'

interface SourcesPanelProps {
  sources: Source[]
  selectedSource: string | null
  onSelectSource: (id: string | null) => void
  onAddSource: (name: string, type: string) => void
  onDeleteSource: (id: string) => void
  searchQuery: string
  onSearchChange: (query: string) => void
}

function SourcesPanel({
  sources,
  selectedSource,
  onSelectSource,
  onAddSource,
  onDeleteSource,
  searchQuery,
  onSearchChange,
}: SourcesPanelProps) {
  const [isAdding, setIsAdding] = useState(false)
  const [newFileName, setNewFileName] = useState('')
  const [fileType, setFileType] = useState('pdf')

  const handleAdd = () => {
    if (newFileName.trim()) {
      onAddSource(newFileName.trim(), fileType)
      setNewFileName('')
      setIsAdding(false)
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

  return (
    <div className="w-72 bg-white border-r border-gray-200 flex flex-col">
      <div className="p-4 border-b border-gray-200">
        <div className="flex items-center justify-between mb-3">
          <h2 className="font-semibold text-gray-800">来源</h2>
          <button
            onClick={() => setIsAdding(!isAdding)}
            className="w-8 h-8 rounded-full bg-primary-500 text-white flex items-center justify-center hover:bg-primary-600 transition-colors"
          >
            +
          </button>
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
        {isAdding && (
          <div className="mt-3 p-3 bg-gray-50 rounded-lg">
            <input
              type="text"
              placeholder="文件名"
              value={newFileName}
              onChange={(e) => setNewFileName(e.target.value)}
              className="w-full px-3 py-2 text-sm border border-gray-300 rounded-lg mb-2 focus:outline-none focus:ring-2 focus:ring-primary-500"
              autoFocus
            />
            <select
              value={fileType}
              onChange={(e) => setFileType(e.target.value)}
              className="w-full px-3 py-2 text-sm border border-gray-300 rounded-lg mb-2 focus:outline-none focus:ring-2 focus:ring-primary-500"
            >
              <option value="pdf">PDF</option>
              <option value="markdown">Markdown</option>
              <option value="docx">Word</option>
              <option value="txt">Text</option>
            </select>
            <div className="flex gap-2">
              <button
                onClick={handleAdd}
                className="flex-1 px-3 py-2 text-sm bg-primary-500 text-white rounded-lg hover:bg-primary-600 transition-colors"
              >
                添加
              </button>
              <button
                onClick={() => setIsAdding(false)}
                className="px-3 py-2 text-sm border border-gray-300 rounded-lg hover:bg-gray-100 transition-colors"
              >
                取消
              </button>
            </div>
          </div>
        )}
      </div>

      <div className="flex-1 overflow-y-auto scrollbar-thin">
        <div className="p-2">
          {sources.length === 0 ? (
            <div className="text-center py-8 text-gray-400">
              <div className="text-4xl mb-2">📚</div>
              <p>暂无来源</p>
              <p className="text-sm">点击右上角 + 添加文档</p>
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
                <button
                  onClick={(e) => {
                    e.stopPropagation()
                    onDeleteSource(source.id)
                  }}
                  className="p-1 text-gray-400 hover:text-red-500 transition-colors"
                >
                  ✕
                </button>
              </div>
            ))
          )}
        </div>
      </div>

      <div className="p-4 border-t border-gray-200">
        <div className="flex items-center justify-between text-sm text-gray-500">
          <span>{sources.length} 个来源</span>
          <span className="text-primary-600 cursor-pointer hover:underline">
            管理存储
          </span>
        </div>
      </div>
    </div>
  )
}

export default SourcesPanel
