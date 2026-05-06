import { useState, useRef, useEffect } from 'react'
import { Source } from '../types'
import ConfirmModal from './ConfirmModal'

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
  const [showPreview, setShowPreview] = useState<string | null>(null)
  const [selectedSources, setSelectedSources] = useState<string[]>([])
  const [deleteConfirm, setDeleteConfirm] = useState<{ show: boolean; sourceId: string }>({ show: false, sourceId: '' })
  const [sortBy, setSortBy] = useState<'name' | 'date' | 'size'>('date')
  const [sortOrder, setSortOrder] = useState<'asc' | 'desc'>('desc')
  const [currentPage, setCurrentPage] = useState(1)
  const [showStats, setShowStats] = useState(false)
  
  const fileInputRef = useRef<HTMLInputElement>(null)
  const itemsPerPage = 10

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
    if (!files || files.length === 0) {
      return
    }
    
    for (let i = 0; i < files.length; i++) {
      const file = files[i]
      
      if (file.size === 0) {
        const reader = new FileReader()
        
        reader.onload = function(event) {
          const result = event.target?.result
          
          if (result) {
            let blob: Blob
            if (typeof result === 'string') {
              blob = new Blob([result], { type: file.type })
            } else {
              blob = new Blob([result as ArrayBuffer], { type: file.type })
            }
            
            const newFile = new File([blob], file.name, { type: file.type })
            onAddSource(newFile)
          } else {
            onAddSource(file)
          }
        }
        
        reader.onerror = function() {
          onAddSource(file)
        }
        
        reader.onabort = function() {
          onAddSource(file)
        }
        
        reader.readAsText(file)
      } else {
        onAddSource(file)
      }
    }
    
    e.target.value = ''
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

  const getStatusBadge = (status?: string) => {
	switch (status) {
		case 'uploading':
			return <span className="px-2 py-0.5 text-xs font-medium bg-blue-500 text-white rounded-full shadow-sm">上传中</span>
		case 'processing':
			return <span className="px-2 py-0.5 text-xs font-medium bg-orange-500 text-white rounded-full shadow-sm">处理中</span>
		case 'completed':
			return <span className="px-2 py-0.5 text-xs font-medium bg-emerald-500 text-white rounded-full shadow-sm">已完成</span>
		case 'error':
			return <span className="px-2 py-0.5 text-xs font-medium bg-red-500 text-white rounded-full shadow-sm">出错</span>
		default:
			return null
	}
}

const getSourceBadge = (source?: string) => {
	if (!source) return null
	const badges: Record<string, string> = {
		upload: '上传',
		url: '网页',
		api: 'API',
	}
	return <span className="px-2 py-0.5 text-xs font-medium bg-indigo-500 text-white rounded-full shadow-sm">{badges[source] || source}</span>
}

  const handleSourceClick = (sourceId: string) => {
    if (selectedSources.includes(sourceId)) {
      setSelectedSources(selectedSources.filter(id => id !== sourceId))
    } else if (selectedSources.length > 0) {
      setSelectedSources([...selectedSources, sourceId])
    } else {
      onSelectSource(sourceId)
    }
  }

  const handleToggleSelectAll = () => {
    if (selectedSources.length === filteredSources.length) {
      setSelectedSources([])
    } else {
      setSelectedSources(filteredSources.map(s => s.id))
    }
  }

  const handleBatchDelete = () => {
    selectedSources.forEach(id => onDeleteSource(id))
    setSelectedSources([])
  }

  const toggleSort = (key: 'name' | 'date' | 'size') => {
    if (sortBy === key) {
      setSortOrder(sortOrder === 'asc' ? 'desc' : 'asc')
    } else {
      setSortBy(key)
      setSortOrder('desc')
    }
  }

  const sortedSources = [...sources].sort((a, b) => {
    let comparison = 0
    switch (sortBy) {
      case 'name':
        const nameA = (a.name || '').toLowerCase()
        const nameB = (b.name || '').toLowerCase()
        comparison = nameA.localeCompare(nameB)
        break
      case 'date':
        const dateA = a.date ? new Date(a.date).getTime() : 0
        const dateB = b.date ? new Date(b.date).getTime() : 0
        comparison = dateB - dateA
        break
      case 'size':
        const sizeA = typeof a.size === 'number' ? a.size : 0
        const sizeB = typeof b.size === 'number' ? b.size : 0
        comparison = sizeA - sizeB
        break
    }
    return sortOrder === 'asc' ? comparison : -comparison
  })

  const formatSize = (bytes: number): string => {
    if (bytes < 1024) return bytes + ' B'
    if (bytes < 1024 * 1024) return (bytes / 1024).toFixed(1) + ' KB'
    return (bytes / (1024 * 1024)).toFixed(1) + ' MB'
  }

  const filteredSources = sortedSources.filter(source =>
    source.name.toLowerCase().includes(searchQuery.toLowerCase())
  )

  const totalPages = Math.ceil(filteredSources.length / itemsPerPage)
  const paginatedSources = filteredSources.slice(
    (currentPage - 1) * itemsPerPage,
    currentPage * itemsPerPage
  )

  const totalSize = sources.reduce((acc, s) => acc + (typeof s.size === 'number' ? s.size : 0), 0)
  const formatTotalSize = (bytes: number): string => {
    if (bytes < 1024) return bytes + ' B'
    if (bytes < 1024 * 1024) return (bytes / 1024).toFixed(1) + ' KB'
    return (bytes / (1024 * 1024)).toFixed(1) + ' MB'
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
      <div className="p-4 border-b border-gray-100 bg-white/80 backdrop-blur-sm flex-shrink-0">
        <div className="flex items-center justify-between mb-3">
          <div className="flex items-center gap-2.5">
            <div className="p-1.5 bg-gradient-to-br from-primary-500 to-primary-600 rounded-xl shadow-sm">
              <svg className="w-4 h-4 text-white" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M4 6a2 2 0 012-2h2a2 2 0 012 2v2a2 2 0 01-2 2H6a2 2 0 01-2-2V6zM14 6a2 2 0 012-2h2a2 2 0 012 2v2a2 2 0 01-2 2h-2a2 2 0 01-2-2V6zM4 16a2 2 0 012-2h2a2 2 0 012 2v2a2 2 0 01-2 2H6a2 2 0 01-2-2v-2zM14 16a2 2 0 012-2h2a2 2 0 012 2v2a2 2 0 01-2 2h-2a2 2 0 01-2-2v-2z" />
              </svg>
            </div>
            <h2 className="font-bold text-gray-800 text-base">来源</h2>
            <span className="px-2.5 py-0.5 text-xs font-medium bg-gradient-to-r from-primary-50 to-primary-100 text-primary-600 rounded-full">
              {sources.length} 个文档
            </span>
          </div>
          <div className="flex items-center gap-1.5">
            <button
              onClick={() => setShowStats(!showStats)}
              className={`p-2 rounded-xl transition-all duration-200 ${showStats ? 'bg-gradient-to-r from-primary-500 to-primary-600 text-white shadow-md' : 'bg-gray-50 hover:bg-gray-100 text-gray-600'}`}
              title="统计信息"
            >
              <svg className="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M9 19v-6a2 2 0 00-2-2H5a2 2 0 00-2 2v6a2 2 0 002 2h2a2 2 0 002-2zm0 0V9a2 2 0 012-2h2a2 2 0 012 2v10m-6 0a2 2 0 002 2h2a2 2 0 002-2m0 0V5a2 2 0 012-2h2a2 2 0 012 2v14a2 2 0 01-2 2h-2a2 2 0 01-2-2z" />
              </svg>
            </button>
            <button
              onClick={handleAddClick}
              onMouseEnter={() => !isLoggedIn && setShowAddTooltip(true)}
              onMouseLeave={() => setShowAddTooltip(false)}
              disabled={!isLoggedIn}
              className={`w-8 h-8 rounded-xl flex items-center justify-center transition-all duration-200 ${
                isLoggedIn
                  ? 'bg-gradient-to-r from-primary-500 to-primary-600 text-white hover:shadow-lg hover:scale-105'
                  : 'bg-gray-100 text-gray-400 cursor-not-allowed'
              }`}
            >
              <svg className="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M12 4v16m8-8H4" />
              </svg>
            </button>
            {showAddTooltip && (
              <div className="absolute right-full mr-2 top-1/2 -translate-y-1/2 bg-gray-800 text-white text-xs px-3 py-1.5 rounded-lg whitespace-nowrap z-10 shadow-lg">
                请先登录
              </div>
            )}
          </div>
        </div>

        {showStats && (
          <div className="mb-3 p-4 bg-gradient-to-br from-gray-50 to-gray-100 rounded-xl">
            <div className="grid grid-cols-2 gap-3 text-sm">
              <div className="p-2.5 bg-white rounded-lg shadow-sm">
                <span className="text-xs text-gray-500">总文档数</span>
                <p className="font-bold text-gray-800 text-lg">{sources.length}</p>
              </div>
              <div className="p-2.5 bg-white rounded-lg shadow-sm">
                <span className="text-xs text-gray-500">总大小</span>
                <p className="font-bold text-gray-800 text-lg">{formatTotalSize(totalSize)}</p>
              </div>
              <div className="p-2.5 bg-white rounded-lg shadow-sm">
                <span className="text-xs text-gray-500">已完成</span>
                <p className="font-bold text-emerald-600 text-lg">
                  {sources.filter(s => s.status === 'completed').length}
                </p>
              </div>
              <div className="p-2.5 bg-white rounded-lg shadow-sm">
                <span className="text-xs text-gray-500">处理中</span>
                <p className="font-bold text-orange-600 text-lg">
                  {sources.filter(s => s.status === 'processing' || s.status === 'uploading').length}
                </p>
              </div>
            </div>
          </div>
        )}

        <div className="relative">
          <input
            type="text"
            placeholder="搜索来源..."
            value={searchQuery}
            onChange={(e) => {
              onSearchChange(e.target.value)
              setCurrentPage(1)
            }}
            className="w-full px-4 py-2.5 pl-10 text-sm bg-gray-50 border border-gray-200 rounded-xl focus:outline-none focus:ring-2 focus:ring-primary-500 focus:border-transparent transition-all"
          />
          <div className="absolute left-3.5 top-1/2 -translate-y-1/2 text-gray-400">
            <svg className="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M21 21l-6-6m2-5a7 7 0 11-14 0 7 7 0 0114 0z" />
            </svg>
          </div>
        </div>

        {showUploadArea && isLoggedIn && (
          <div 
            className={`mt-3 p-5 border-2 border-dashed rounded-xl transition-all duration-200 text-center ${
              isDragging 
                ? 'border-primary-500 bg-gradient-to-br from-primary-50 to-primary-100' 
                : 'border-gray-200 bg-gray-50 hover:border-primary-300'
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
            <div className="w-12 h-12 mx-auto mb-3 bg-white rounded-full flex items-center justify-center shadow-md">
              <svg className="w-6 h-6 text-primary-500" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M7 16a4 4 0 01-.88-7.903A5 5 0 1115.9 6L16 6a5 5 0 011 9.9M15 13l-3-3m0 0l-3 3m3-3v12" />
              </svg>
            </div>
            <p className="text-sm font-medium text-gray-700 mb-3">
              {isDragging ? '释放以上传文件' : '拖拽文件到此处或点击选择文件'}
            </p>
            <button
              onClick={() => fileInputRef.current?.click()}
              className="px-5 py-2.5 text-sm font-medium bg-gradient-to-r from-primary-500 to-primary-600 text-white rounded-xl hover:shadow-lg transition-all hover:scale-105"
            >
              选择文件
            </button>
            <p className="text-xs text-gray-400 mt-3">
              支持 PDF, Markdown, Word, Text 格式
            </p>
            <button
              onClick={() => setShowUploadArea(false)}
              className="mt-2 text-xs text-gray-500 hover:text-gray-700 font-medium"
            >
              取消
            </button>
          </div>
        )}
      </div>

      {selectedSources.length > 0 && (
        <div className="p-2 bg-primary-50 border-b border-primary-100">
          <div className="flex items-center justify-between">
            <span className="text-sm text-primary-600">
              已选择 {selectedSources.length} 个文档
            </span>
            <div className="flex items-center gap-2">
              <button
                onClick={handleToggleSelectAll}
                className="text-sm text-primary-500 hover:text-primary-700"
              >
                全选
              </button>
              <button
                onClick={handleBatchDelete}
                className="text-sm text-red-500 hover:text-red-700"
              >
                批量删除
              </button>
            </div>
          </div>
        </div>
      )}

      <div className="flex-1 overflow-y-auto p-2">
        {sources.length === 0 ? (
          <div className="flex flex-col items-center justify-center py-12 px-4">
            <div className="w-20 h-20 mb-4 bg-gradient-to-br from-gray-100 to-gray-200 rounded-2xl flex items-center justify-center shadow-lg">
              <svg className="w-10 h-10 text-gray-400" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={1.5} d="M12 6.253v13m0-13C10.832 5.477 9.246 5 7.5 5S4.168 5.477 3 6.253v13C4.168 18.477 5.754 18 7.5 18s3.332.477 4.5 1.253m0-13C13.168 5.477 14.754 5 16.5 5c1.747 0 3.332.477 4.5 1.253v13C19.832 18.477 18.247 18 16.5 18c-1.746 0-3.332.477-4.5 1.253" />
              </svg>
            </div>
            <h3 className="text-lg font-semibold text-gray-700 mb-2">暂无来源</h3>
            <p className="text-sm text-gray-500 mb-4">
              {isLoggedIn ? '点击右上角 + 添加您的第一个文档' : '登录后即可添加文档'}
            </p>
            {!isLoggedIn && (
              <button
                onClick={onLoginClick}
                className="px-4 py-2 text-sm font-medium bg-gradient-to-r from-primary-500 to-primary-600 text-white rounded-xl hover:shadow-lg transition-all hover:scale-105"
              >
                立即登录
              </button>
            )}
          </div>
        ) : (
          <>
            <div className="flex items-center gap-1 mb-3 px-2">
              {selectedSources.length === 0 && (
                <>
                  <button
                    onClick={() => toggleSort('name')}
                    className={`px-3 py-1.5 rounded-lg text-xs font-medium transition-all duration-200 ${
                      sortBy === 'name'
                        ? 'bg-gradient-to-r from-primary-500 to-primary-600 text-white shadow-md'
                        : 'bg-gray-100 text-gray-600 hover:bg-gray-200 hover:shadow-sm'
                    }`}
                  >
                    <span className="flex items-center gap-1">
                      <svg className="w-3 h-3" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                        <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M12 6.253v13m0-13C10.832 5.477 9.246 5 7.5 5S4.168 5.477 3 6.253v13C4.168 18.477 5.754 18 7.5 18s3.332.477 4.5 1.253m0-13C13.168 5.477 14.754 5 16.5 5c1.747 0 3.332.477 4.5 1.253v13C19.832 18.477 18.247 18 16.5 18c-1.746 0-3.332.477-4.5 1.253" />
                      </svg>
                      名称
                      {sortBy === 'name' && (
                        <svg className={`w-3 h-3 transition-transform ${sortOrder === 'asc' ? '' : 'rotate-180'}`} fill="none" stroke="currentColor" viewBox="0 0 24 24">
                          <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M5 15l7-7 7 7" />
                        </svg>
                      )}
                    </span>
                  </button>
                  <button
                    onClick={() => toggleSort('date')}
                    className={`px-3 py-1.5 rounded-lg text-xs font-medium transition-all duration-200 ${
                      sortBy === 'date'
                        ? 'bg-gradient-to-r from-primary-500 to-primary-600 text-white shadow-md'
                        : 'bg-gray-100 text-gray-600 hover:bg-gray-200 hover:shadow-sm'
                    }`}
                  >
                    <span className="flex items-center gap-1">
                      <svg className="w-3 h-3" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                        <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M8 7V3m8 4V3m-9 8h10M5 21h14a2 2 0 002-2V7a2 2 0 00-2-2H5a2 2 0 00-2 2v12a2 2 0 002 2z" />
                      </svg>
                      日期
                      {sortBy === 'date' && (
                        <svg className={`w-3 h-3 transition-transform ${sortOrder === 'asc' ? '' : 'rotate-180'}`} fill="none" stroke="currentColor" viewBox="0 0 24 24">
                          <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M5 15l7-7 7 7" />
                        </svg>
                      )}
                    </span>
                  </button>
                  <button
                    onClick={() => toggleSort('size')}
                    className={`px-3 py-1.5 rounded-lg text-xs font-medium transition-all duration-200 ${
                      sortBy === 'size'
                        ? 'bg-gradient-to-r from-primary-500 to-primary-600 text-white shadow-md'
                        : 'bg-gray-100 text-gray-600 hover:bg-gray-200 hover:shadow-sm'
                    }`}
                  >
                    <span className="flex items-center gap-1">
                      <svg className="w-3 h-3" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                        <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M4 7v10c0 2.21 3.582 4 8 4s8-1.79 8-4V7M4 7c0 2.21 3.582 4 8 4s8-1.79 8-4M4 7c0-2.21 3.582-4 8-4s8 1.79 8 4m0 5c0 2.21-3.582 4-8 4s-8-1.79-8-4" />
                      </svg>
                      大小
                      {sortBy === 'size' && (
                        <svg className={`w-3 h-3 transition-transform ${sortOrder === 'asc' ? '' : 'rotate-180'}`} fill="none" stroke="currentColor" viewBox="0 0 24 24">
                          <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M5 15l7-7 7 7" />
                        </svg>
                      )}
                    </span>
                  </button>
                </>
              )}
            </div>

            {paginatedSources.map((source) => (
              <div
                key={source.id}
                className={`group relative flex items-center gap-3 p-3 rounded-xl cursor-pointer transition-all duration-200 ${
                  selectedSource === source.id
                    ? 'bg-gradient-to-r from-primary-50 to-primary-100 border-2 border-primary-300 shadow-md'
                    : selectedSources.includes(source.id)
                    ? 'bg-gradient-to-r from-blue-50 to-blue-100 border-2 border-blue-300 shadow-md'
                    : 'bg-white border border-gray-100 hover:border-gray-200 hover:shadow-md hover:-translate-y-0.5'
                }`}
                onClick={() => handleSourceClick(source.id)}
                onContextMenu={(e) => {
                  e.preventDefault()
                  if (!selectedSources.includes(source.id)) {
                    setSelectedSources([source.id])
                  }
                }}
              >
                <div className="flex items-center gap-2">
                  {selectedSources.length > 0 && (
                    <input
                      type="checkbox"
                      checked={selectedSources.includes(source.id)}
                      onChange={(e) => {
                        e.stopPropagation()
                        if (e.target.checked) {
                          setSelectedSources([...selectedSources, source.id])
                        } else {
                          setSelectedSources(selectedSources.filter(id => id !== source.id))
                        }
                      }}
                      className="mt-0.5 w-4 h-4 rounded border-gray-300 text-primary-600 focus:ring-primary-500"
                    />
                  )}
                  <div className="p-2.5 bg-gradient-to-br from-gray-50 to-gray-100 rounded-xl shadow-sm">
                    <span className="text-xl">{getFileIcon(source.type)}</span>
                  </div>
                </div>
                <div className="flex-1 min-w-0">
                  <p className="text-sm font-semibold text-gray-800 truncate">
                    {source.name}
                  </p>
                  <div className="flex items-center justify-between mt-1.5">
                    <div className="flex items-center gap-2">
                      {getStatusBadge(source.status)}
                      {getSourceBadge(source.source)}
                    </div>
                    <div className="flex items-center gap-1 opacity-0 group-hover:opacity-100 transition-opacity">
                      <button
                        onClick={(e) => {
                          e.stopPropagation()
                          setShowPreview(source.id)
                        }}
                        className="p-2 bg-gray-50 hover:bg-blue-50 hover:text-blue-600 rounded-lg transition-all"
                        title="预览"
                      >
                        <svg className="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                          <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M15 12a3 3 0 11-6 0 3 3 0 016 0z" />
                          <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M2.458 12C3.732 7.943 7.523 5 12 5c4.478 0 8.268 2.943 9.542 7-1.274 4.057-5.064 7-9.542 7-4.477 0-8.268-2.943-9.542-7z" />
                        </svg>
                      </button>
                      {isLoggedIn && (
                        <button
                          onClick={(e) => {
                            e.stopPropagation()
                            setDeleteConfirm({ show: true, sourceId: source.id })
                          }}
                          className="p-2 bg-gray-50 hover:bg-red-50 hover:text-red-600 rounded-lg transition-all"
                          title="Delete"
                        >
                          <svg className="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                            <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M19 7l-.867 12.142A2 2 0 0116.138 21H7.862a2 2 0 01-1.995-1.858L5 7m5 4v6m4-6v6m1-10V4a1 1 0 00-1-1h-4a1 1 0 00-1 1v3M4 7h16" />
                          </svg>
                        </button>
                      )}
                    </div>
                  </div>
                  <div className="flex items-center gap-3 mt-1.5 text-xs text-gray-500">
                    <span className="flex items-center gap-1">
                      <span className="w-1.5 h-1.5 rounded-full bg-gray-400"></span>
                      {formatSize(source.size)}
                    </span>
                    <span className="flex items-center gap-1">
                      <span className="w-1.5 h-1.5 rounded-full bg-gray-400"></span>
                      {source.date}
                    </span>
                    {source.chunkCount !== undefined && (
                      <span className="flex items-center gap-1">
                        <span className="w-1.5 h-1.5 rounded-full bg-gray-400"></span>
                        {source.chunkCount} 段
                      </span>
                    )}
                  </div>
                  {source.status === 'uploading' || source.status === 'processing' ? (
                    <div className="mt-2">
                      <div className="h-1.5 bg-gray-100 rounded-full overflow-hidden">
                        <div
                          className={`h-full transition-all duration-300 rounded-full ${
                            source.status === 'uploading' ? 'bg-gradient-to-r from-blue-400 to-blue-600' : 'bg-gradient-to-r from-orange-400 to-orange-600'
                          }`}
                          style={{ width: `${source.progress || 50}%` }}
                        />
                      </div>
                    </div>
                  ) : null}
                </div>
              </div>
            ))}

            {totalPages > 1 && (
              <div className="flex items-center justify-center gap-1.5 mt-4 pb-2">
                <button
                  onClick={() => setCurrentPage(p => Math.max(1, p - 1))}
                  disabled={currentPage === 1}
                  className="w-8 h-8 flex items-center justify-center rounded-lg border border-gray-200 hover:border-primary-300 hover:bg-primary-50 hover:text-primary-600 disabled:opacity-40 disabled:cursor-not-allowed transition-all"
                >
                  <svg className="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                    <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M15 19l-7-7 7-7" />
                  </svg>
                </button>
                {Array.from({ length: totalPages }, (_, i) => i + 1).map(page => (
                  <button
                    key={page}
                    onClick={() => setCurrentPage(page)}
                    className={`w-8 h-8 flex items-center justify-center rounded-lg text-sm font-medium transition-all ${
                      currentPage === page
                        ? 'bg-gradient-to-r from-primary-500 to-primary-600 text-white shadow-md'
                        : 'border border-gray-200 hover:border-primary-300 hover:bg-primary-50 hover:text-primary-600'
                    }`}
                  >
                    {page}
                  </button>
                ))}
                <button
                  onClick={() => setCurrentPage(p => Math.min(totalPages, p + 1))}
                  disabled={currentPage === totalPages}
                  className="w-8 h-8 flex items-center justify-center rounded-lg border border-gray-200 hover:border-primary-300 hover:bg-primary-50 hover:text-primary-600 disabled:opacity-40 disabled:cursor-not-allowed transition-all"
                >
                  <svg className="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                    <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M9 5l7 7-7 7" />
                  </svg>
                </button>
              </div>
            )}
          </>
        )}
      </div>

      {showPreview && (
        <div className="fixed inset-0 bg-black bg-opacity-50 flex items-center justify-center z-50 p-4">
          <div className="bg-white rounded-xl shadow-xl max-w-2xl w-full max-h-[80vh] overflow-hidden">
            <div className="flex items-center justify-between p-4 border-b border-gray-200">
              <h3 className="font-semibold text-gray-800">文档预览</h3>
              <button
                onClick={() => setShowPreview(null)}
                className="text-gray-500 hover:text-gray-700 text-xl"
              >
                ✕
              </button>
            </div>
            <div className="p-6 overflow-y-auto max-h-[calc(80vh-80px)]">
              <div className="flex items-center gap-4 mb-4">
                <span className="text-4xl">{getFileIcon(sources.find(s => s.id === showPreview)?.type || '')}</span>
                <div>
                  <h4 className="font-medium text-gray-800">
                    {sources.find(s => s.id === showPreview)?.name}
                  </h4>
                  <p className="text-sm text-gray-500">
                    {sources.find(s => s.id === showPreview)?.size} • {sources.find(s => s.id === showPreview)?.date}
                  </p>
                </div>
              </div>
              <div className="p-4 bg-gray-50 rounded-lg">
                <p className="text-sm text-gray-600 mb-2">文档内容：</p>
                <pre className="whitespace-pre-wrap text-sm text-gray-700 max-h-64 overflow-y-auto">
                  {sources.find(s => s.id === showPreview)?.content || '暂无内容'}
                </pre>
              </div>
              <div className="mt-4 grid grid-cols-2 gap-4 text-sm">
                <div className="p-3 bg-blue-50 rounded-lg">
                  <span className="text-blue-600">来源类型</span>
                  <p className="font-medium text-gray-800">
                    {sources.find(s => s.id === showPreview)?.source || '上传'}
                  </p>
                </div>
                <div className="p-3 bg-green-50 rounded-lg">
                  <span className="text-green-600">处理状态</span>
                  <p className="font-medium text-gray-800">
                    {sources.find(s => s.id === showPreview)?.status || '已完成'}
                  </p>
                </div>
                <div className="p-3 bg-purple-50 rounded-lg">
                  <span className="text-purple-600">分段数</span>
                  <p className="font-medium text-gray-800">
                    {sources.find(s => s.id === showPreview)?.chunkCount || '-'}
                  </p>
                </div>
                <div className="p-3 bg-orange-50 rounded-lg">
                  <span className="text-orange-600">Token数</span>
                  <p className="font-medium text-gray-800">
                    {sources.find(s => s.id === showPreview)?.tokenCount || '-'}
                  </p>
                </div>
              </div>
            </div>
          </div>
        </div>
      )}

      <ConfirmModal
        isOpen={deleteConfirm.show}
        onClose={() => setDeleteConfirm({ show: false, sourceId: '' })}
        onConfirm={() => onDeleteSource(deleteConfirm.sourceId)}
      />
    </div>
  )
}

export default SourcesPanel