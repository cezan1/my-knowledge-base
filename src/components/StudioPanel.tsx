import { useState } from 'react'
import { Tool } from '../types'

interface StudioPanelProps {
  tools: Tool[]
  isLoggedIn: boolean
  onLoginClick: () => void
  showSearch?: boolean
}

function StudioPanel({ tools, isLoggedIn, onLoginClick, showSearch = false }: StudioPanelProps) {
  const [selectedTool, setSelectedTool] = useState<string | null>(null)
  const [isProcessing, setIsProcessing] = useState(false)
  const [searchQuery, setSearchQuery] = useState('')

  const handleToolClick = (tool: Tool) => {
    if (!isLoggedIn) {
      onLoginClick()
      return
    }
    
    setSelectedTool(tool.id)
    setIsProcessing(true)
    setTimeout(() => {
      setIsProcessing(false)
    }, 2000)
  }

  const filteredTools = tools.filter(tool =>
    tool.name.toLowerCase().includes(searchQuery.toLowerCase()) ||
    tool.description.toLowerCase().includes(searchQuery.toLowerCase())
  )

  return (
    <div className="p-4">
      <div className="border-b border-gray-200 pb-4 mb-4">
        <h2 className="font-semibold text-gray-800 mb-3">工作室</h2>
        <p className="text-xs text-gray-500 mb-3">从您的资料创建内容</p>
        {showSearch && (
          <div className="relative">
            <input
              type="text"
              placeholder="搜索工具..."
              value={searchQuery}
              onChange={(e) => setSearchQuery(e.target.value)}
              className="w-full px-3 py-2 pl-10 text-sm border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-primary-500 focus:border-transparent"
            />
            <span className="absolute left-3 top-1/2 -translate-y-1/2 text-gray-400">🔍</span>
          </div>
        )}
      </div>

      <div className="overflow-y-auto scrollbar-thin">
        {!isLoggedIn ? (
          <div className="text-center py-6">
            <div className="text-4xl mb-3">🔒</div>
            <p className="text-gray-500 text-sm mb-3">请登录以使用工作室功能</p>
            <button
              onClick={onLoginClick}
              className="px-4 py-2 bg-primary-500 hover:bg-primary-600 text-white text-sm font-medium rounded-lg transition-colors"
            >
              立即登录
            </button>
          </div>
        ) : (
          <>
            <div className="grid grid-cols-2 gap-3 mb-4">
              {filteredTools.map((tool) => (
                <button
                  key={tool.id}
                  onClick={() => handleToolClick(tool)}
                  disabled={isProcessing}
                  className={`flex flex-col items-center p-3 rounded-xl transition-all ${
                    selectedTool === tool.id && isProcessing
                      ? 'bg-primary-100 ring-2 ring-primary-500'
                      : 'bg-gray-50 hover:bg-gray-100'
                  }`}
                >
                  <span className="text-2xl mb-2">{tool.icon}</span>
                  <span className="text-xs font-medium text-gray-700">
                    {tool.name}
                  </span>
                </button>
              ))}
            </div>

            {selectedTool && (
              <div className="p-4 bg-gradient-to-br from-primary-50 to-blue-50 rounded-xl mb-4">
                <div className="flex items-center gap-2 mb-2">
                  <span className="text-xl">
                    {tools.find(t => t.id === selectedTool)?.icon}
                  </span>
                  <span className="font-medium text-gray-800">
                    {tools.find(t => t.id === selectedTool)?.name}
                  </span>
                </div>
                {isProcessing ? (
                  <div className="flex items-center gap-2">
                    <div className="w-4 h-4 border-2 border-primary-500 border-t-transparent rounded-full animate-spin" />
                    <span className="text-sm text-gray-600">生成中...</span>
                  </div>
                ) : (
                  <>
                    <p className="text-sm text-gray-600 mb-3">
                      {tools.find(t => t.id === selectedTool)?.description}
                    </p>
                    <button className="w-full px-4 py-2 bg-primary-500 text-white text-sm rounded-lg hover:bg-primary-600 transition-colors">
                      生成内容
                    </button>
                  </>
                )}
              </div>
            )}

            <div className="p-4 bg-gray-50 rounded-xl">
              <h3 className="font-medium text-gray-800 mb-2">使用提示</h3>
              <ul className="space-y-2 text-xs text-gray-600">
                <li className="flex items-start gap-2">
                  <span>•</span>
                  <span>上传文档后，AI 会自动分析内容</span>
                </li>
                <li className="flex items-start gap-2">
                  <span>•</span>
                  <span>在对话中提问获取针对性回答</span>
                </li>
                <li className="flex items-start gap-2">
                  <span>•</span>
                  <span>使用工作室工具创建多种格式输出</span>
                </li>
              </ul>
            </div>
          </>
        )}
      </div>
    </div>
  )
}

export default StudioPanel