import { useState } from 'react'
import { Tool } from '../types'

interface StudioPanelProps {
  tools: Tool[]
}

function StudioPanel({ tools }: StudioPanelProps) {
  const [selectedTool, setSelectedTool] = useState<string | null>(null)
  const [isProcessing, setIsProcessing] = useState(false)

  const handleToolClick = (tool: Tool) => {
    setSelectedTool(tool.id)
    setIsProcessing(true)
    setTimeout(() => {
      setIsProcessing(false)
    }, 2000)
  }

  return (
    <div className="w-72 bg-white border-l border-gray-200 flex flex-col">
      <div className="p-4 border-b border-gray-200">
        <h2 className="font-semibold text-gray-800">工作室</h2>
        <p className="text-xs text-gray-500 mt-1">从您的资料创建内容</p>
      </div>

      <div className="flex-1 overflow-y-auto p-4 scrollbar-thin">
        <div className="grid grid-cols-2 gap-3">
          {tools.map((tool) => (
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
          <div className="mt-6 p-4 bg-gradient-to-br from-primary-50 to-blue-50 rounded-xl">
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

        <div className="mt-6 p-4 bg-gray-50 rounded-xl">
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
      </div>

      <div className="p-4 border-t border-gray-200">
        <div className="flex items-center justify-between text-xs text-gray-500">
          <span>已使用 0/50 来源</span>
          <span className="text-primary-600 cursor-pointer hover:underline">
            升级 Pro
          </span>
        </div>
      </div>
    </div>
  )
}

export default StudioPanel
