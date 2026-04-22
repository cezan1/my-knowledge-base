import { useState } from 'react'
import { authApi, User } from '../services/api'

interface AuthModalProps {
  isOpen: boolean
  onClose: () => void
  onLogin: (user: User) => void
}

type AuthMode = 'login' | 'register'

export default function AuthModal({ isOpen, onClose, onLogin }: AuthModalProps) {
  const [mode, setMode] = useState<AuthMode>('login')
  const [email, setEmail] = useState('')
  const [password, setPassword] = useState('')
  const [name, setName] = useState('')
  const [error, setError] = useState('')
  const [loading, setLoading] = useState(false)

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault()
    setError('')
    setLoading(true)

    try {
      if (mode === 'login') {
        const response = await authApi.login(email, password)
        if (response.success && response.data) {
          localStorage.setItem('token', response.data.token)
          localStorage.setItem('user', JSON.stringify(response.data.user))
          onLogin(response.data.user)
          onClose()
        } else {
          setError(response.error || '登录失败，请检查邮箱和密码')
        }
      } else {
        const response = await authApi.register(email, password, name)
        if (response.success && response.data) {
          await authApi.login(email, password).then(loginResponse => {
            if (loginResponse.success && loginResponse.data) {
              localStorage.setItem('token', loginResponse.data.token)
              localStorage.setItem('user', JSON.stringify(loginResponse.data.user))
              onLogin(loginResponse.data.user)
              onClose()
            }
          })
        } else {
          setError(response.error || '注册失败')
        }
      }
    } catch (err) {
      setError('网络错误，请稍后重试')
    } finally {
      setLoading(false)
    }
  }

  if (!isOpen) return null

  return (
    <div 
      className="fixed inset-0 bg-black/50 flex items-center justify-center z-50"
      onClick={onClose}
    >
      <div 
        className="bg-white rounded-2xl shadow-xl w-full max-w-md mx-4 overflow-hidden"
        onClick={(e) => e.stopPropagation()}
      >
        <div className="bg-gradient-to-r from-primary-500 to-primary-700 px-6 py-8">
          <h2 className="text-2xl font-bold text-white text-center">
            {mode === 'login' ? '欢迎回来' : '创建账号'}
          </h2>
          <p className="text-primary-100 text-center mt-2">
            {mode === 'login' ? '登录您的知识库账号' : '开始您的知识管理之旅'}
          </p>
        </div>

        <form onSubmit={handleSubmit} className="px-6 py-6">
          {error && (
            <div className="mb-4 p-3 bg-red-50 border border-red-200 rounded-lg text-red-600 text-sm">
              {error}
            </div>
          )}

          {mode === 'register' && (
            <div className="mb-4">
              <label className="block text-sm font-medium text-gray-700 mb-1">
                用户名
              </label>
              <input
                type="text"
                value={name}
                onChange={(e) => setName(e.target.value)}
                className="w-full px-4 py-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-primary-500 focus:border-primary-500 outline-none transition"
                placeholder="请输入用户名"
                required
              />
            </div>
          )}

          <div className="mb-4">
            <label className="block text-sm font-medium text-gray-700 mb-1">
              邮箱地址
            </label>
            <input
              type="email"
              value={email}
              onChange={(e) => setEmail(e.target.value)}
              className="w-full px-4 py-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-primary-500 focus:border-primary-500 outline-none transition"
              placeholder="请输入邮箱"
              required
            />
          </div>

          <div className="mb-6">
            <label className="block text-sm font-medium text-gray-700 mb-1">
              密码
            </label>
            <input
              type="password"
              value={password}
              onChange={(e) => setPassword(e.target.value)}
              className="w-full px-4 py-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-primary-500 focus:border-primary-500 outline-none transition"
              placeholder="请输入密码（至少6位）"
              required
              minLength={6}
            />
          </div>

          <button
            type="submit"
            disabled={loading}
            className="w-full bg-primary-500 hover:bg-primary-600 text-white font-semibold py-3 px-4 rounded-lg transition disabled:opacity-50 disabled:cursor-not-allowed"
          >
            {loading ? '处理中...' : (mode === 'login' ? '登录' : '注册')}
          </button>

          <div className="mt-4 text-center">
            <button
              type="button"
              onClick={() => {
                setMode(mode === 'login' ? 'register' : 'login')
                setError('')
              }}
              className="text-primary-500 hover:text-primary-600 font-medium"
            >
              {mode === 'login'
                ? '还没有账号？立即注册'
                : '已有账号？立即登录'}
            </button>
          </div>

          <div className="mt-4 pt-4 border-t border-gray-200">
            <button
              type="button"
              onClick={() => {
                const testUser = { id: '550e8400-e29b-41d4-a716-446655440000', email: 'test1@qq.com', name: 'test1' }
                localStorage.setItem('token', 'test-token')
                localStorage.setItem('user', JSON.stringify(testUser))
                onLogin(testUser)
                onClose()
              }}
              className="w-full bg-gray-100 hover:bg-gray-200 text-gray-700 font-medium py-2 px-4 rounded-lg transition"
            >
              测试登录
            </button>
          </div>
        </form>
      </div>
    </div>
  )
}
