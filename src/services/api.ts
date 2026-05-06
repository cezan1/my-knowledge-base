const API_BASE = '/api'

interface ApiResponse<T> {
  success: boolean
  data?: T
  error?: string
  message?: string
}

const TIMEOUT = 60000

function createRequestOptions(method: string, requiresAuth: boolean, body?: any): RequestInit {
  const options: RequestInit = {
    method,
    headers: {} as Record<string, string>,
    signal: AbortController ? (new AbortController()).signal : undefined,
  }

  if (requiresAuth) {
    const token = localStorage.getItem('token')
    if (token) {
      (options.headers as Record<string, string>)['Authorization'] = `Bearer ${token}`
    }
  }

  if (body) {
    if (body instanceof FormData) {
      options.body = body
    } else {
      (options.headers as Record<string, string>)['Content-Type'] = 'application/json'
      options.body = JSON.stringify(body)
    }
  }

  return options
}

async function request<T>(url: string, options: RequestInit): Promise<ApiResponse<T>> {
  const controller = new AbortController()
  const timeoutId = setTimeout(() => controller.abort(), TIMEOUT)

  options.signal = controller.signal

  try {
    const response = await fetch(url, options)
    return response.json()
  } catch (error) {
    if (error instanceof DOMException && error.name === 'AbortError') {
      return { success: false, error: '请求超时' }
    }
    return { success: false, error: '网络错误或服务不可用' }
  } finally {
    clearTimeout(timeoutId)
  }
}

export const documentApi = {
  async list(): Promise<ApiResponse<any[]>> {
    const options = createRequestOptions('POST', true, {})
    return request(`${API_BASE}/documents/list`, options)
  },

  async upload(file: File): Promise<ApiResponse<any>> {
    const formData = new FormData()
    formData.append('file', file)
    const options = createRequestOptions('POST', true, formData)
    delete (options.headers as Record<string, string>)['Content-Type']
    return request(`${API_BASE}/documents/upload`, options)
  },

  async delete(id: string): Promise<ApiResponse<void>> {
    const options = createRequestOptions('POST', true, { document_id: id })
    return request(`${API_BASE}/documents/delete`, options)
  }
}

export const conversationApi = {
  async list(): Promise<ApiResponse<any[]>> {
    const options = createRequestOptions('POST', true, {})
    return request(`${API_BASE}/conversations/list`, options)
  },

  async create(title: string, modelName: string): Promise<ApiResponse<any>> {
    const options = createRequestOptions('POST', true, { title, modelName })
    return request(`${API_BASE}/conversations/create`, options)
  },

  async get(id: string): Promise<ApiResponse<any>> {
    const options = createRequestOptions('POST', true, { conversation_id: id })
    return request(`${API_BASE}/conversations/get`, options)
  },

  async delete(id: string): Promise<ApiResponse<void>> {
    const options = createRequestOptions('POST', true, { conversation_id: id })
    return request(`${API_BASE}/conversations/delete`, options)
  },

  async updateTitle(id: string, title: string): Promise<ApiResponse<any>> {
    const options = createRequestOptions('POST', true, { conversation_id: id, title })
    return request(`${API_BASE}/conversations/update-title`, options)
  },

  async sendMessage(conversationId: string, content: string, documentIds?: string[]): Promise<ApiResponse<any>> {
    const options = createRequestOptions('POST', true, { conversation_id: conversationId, content, document_ids: documentIds })
    return request(`${API_BASE}/conversations/send-message`, options)
  }
}

export const authApi = {
  async login(email: string, password: string): Promise<ApiResponse<any>> {
    const options = createRequestOptions('POST', false, { email, password })
    return request(`${API_BASE}/auth/login`, options)
  },

  async register(email: string, password: string, name: string, avatar?: File): Promise<ApiResponse<any>> {
    const formData = new FormData()
    formData.append('email', email)
    formData.append('password', password)
    formData.append('name', name)
    if (avatar) {
      formData.append('avatar', avatar)
    }
    const options = createRequestOptions('POST', false, formData)
    delete (options.headers as Record<string, string>)['Content-Type']
    return request(`${API_BASE}/auth/register`, options)
  }
}

export const userApi = {
  async updateProfile(name: string, avatar?: File): Promise<ApiResponse<any>> {
    const formData = new FormData()
    formData.append('name', name)
    if (avatar) {
      formData.append('avatar', avatar)
    }
    const options = createRequestOptions('POST', true, formData)
    delete (options.headers as Record<string, string>)['Content-Type']
    return request(`${API_BASE}/users/update`, options)
  }
}

export const configApi = {
  async getValue(key: string): Promise<ApiResponse<string>> {
    const options = createRequestOptions('POST', true, { key })
    return request(`${API_BASE}/config/value`, options)
  }
}