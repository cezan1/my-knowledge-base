const BASE_URL = 'http://localhost:8080/api'

export interface User {
  id: string
  email: string
  name: string
}

export interface Document {
  id: string
  name: string
  type: string
  size: number
  path: string
  content: string
  createdAt: string
}

export interface Message {
  id: string
  role: 'user' | 'assistant'
  content: string
  citations: string[]
}

export interface Conversation {
  id: string
  title: string
  modelName: string
  messages: Message[]
  createdAt: string
}

export interface ApiResponse<T> {
  success: boolean
  data?: T
  error?: string
}

export const authApi = {
  register: async (email: string, password: string, name: string): Promise<ApiResponse<User>> => {
    const response = await fetch(`${BASE_URL}/auth/register`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ email, password, name }),
    })
    return response.json()
  },

  login: async (email: string, password: string): Promise<ApiResponse<{ user: User; token: string }>> => {
    const response = await fetch(`${BASE_URL}/auth/login`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ email, password }),
    })
    return response.json()
  },
}

export const documentApi = {
  upload: async (file: File): Promise<ApiResponse<Document>> => {
    const formData = new FormData()
    formData.append('file', file)
    
    const response = await fetch(`${BASE_URL}/documents/upload`, {
      method: 'POST',
      headers: { Authorization: `Bearer ${localStorage.getItem('token')}` },
      body: formData,
    })
    return response.json()
  },

  list: async (): Promise<ApiResponse<Document[]>> => {
    const response = await fetch(`${BASE_URL}/documents/list`, {
      method: 'POST',
      headers: { 
        'Content-Type': 'application/json',
        Authorization: `Bearer ${localStorage.getItem('token')}`,
      },
      body: JSON.stringify({}),
    })
    return response.json()
  },

  get: async (documentId: string): Promise<ApiResponse<Document>> => {
    const response = await fetch(`${BASE_URL}/documents/get`, {
      method: 'POST',
      headers: { 
        'Content-Type': 'application/json',
        Authorization: `Bearer ${localStorage.getItem('token')}`,
      },
      body: JSON.stringify({ document_id: documentId }),
    })
    return response.json()
  },

  delete: async (documentId: string): Promise<ApiResponse<void>> => {
    const response = await fetch(`${BASE_URL}/documents/delete`, {
      method: 'POST',
      headers: { 
        'Content-Type': 'application/json',
        Authorization: `Bearer ${localStorage.getItem('token')}`,
      },
      body: JSON.stringify({ document_id: documentId }),
    })
    return response.json()
  },

  summary: async (documentId: string): Promise<ApiResponse<{ documentId: string; summary: string }>> => {
    const response = await fetch(`${BASE_URL}/documents/summary`, {
      method: 'POST',
      headers: { 
        'Content-Type': 'application/json',
        Authorization: `Bearer ${localStorage.getItem('token')}`,
      },
      body: JSON.stringify({ document_id: documentId }),
    })
    return response.json()
  },

  mindmap: async (documentId: string): Promise<ApiResponse<{ documentId: string; mindMap: any }>> => {
    const response = await fetch(`${BASE_URL}/documents/mindmap`, {
      method: 'POST',
      headers: { 
        'Content-Type': 'application/json',
        Authorization: `Bearer ${localStorage.getItem('token')}`,
      },
      body: JSON.stringify({ document_id: documentId }),
    })
    return response.json()
  },
}

export const aiApi = {
  listModels: async (): Promise<ApiResponse<string[]>> => {
    const response = await fetch(`${BASE_URL}/ai/models`, {
      method: 'POST',
      headers: { 
        'Content-Type': 'application/json',
        Authorization: `Bearer ${localStorage.getItem('token')}`,
      },
      body: JSON.stringify({}),
    })
    return response.json()
  },
}

export const conversationApi = {
  create: async (title: string, modelName?: string): Promise<ApiResponse<Conversation>> => {
    console.log('[DEBUG] Creating conversation:', { title, modelName, token: localStorage.getItem('token') })
    const response = await fetch(`${BASE_URL}/conversations/create`, {
      method: 'POST',
      headers: { 
        'Content-Type': 'application/json',
        Authorization: `Bearer ${localStorage.getItem('token')}`,
      },
      body: JSON.stringify({ title, modelName }),
    })
    const result = await response.json()
    console.log('[DEBUG] Create conversation response:', result)
    return result
  },

  list: async (): Promise<ApiResponse<Conversation[]>> => {
    console.log('[DEBUG] Loading conversations, token:', localStorage.getItem('token'))
    const response = await fetch(`${BASE_URL}/conversations/list`, {
      method: 'POST',
      headers: { 
        'Content-Type': 'application/json',
        Authorization: `Bearer ${localStorage.getItem('token')}`,
      },
      body: JSON.stringify({}),
    })
    const result = await response.json()
    console.log('[DEBUG] List conversations response:', result)
    return result
  },

  get: async (conversationId: string): Promise<ApiResponse<Conversation>> => {
    const response = await fetch(`${BASE_URL}/conversations/get`, {
      method: 'POST',
      headers: { 
        'Content-Type': 'application/json',
        Authorization: `Bearer ${localStorage.getItem('token')}`,
      },
      body: JSON.stringify({ conversation_id: conversationId }),
    })
    return response.json()
  },

  sendMessage: async (conversationId: string, content: string): Promise<ApiResponse<{
    conversationId: string
    userMessageId: string
    assistantMessageId: string
    assistantContent: string
  }>> => {
    const response = await fetch(`${BASE_URL}/conversations/send-message`, {
      method: 'POST',
      headers: { 
        'Content-Type': 'application/json',
        Authorization: `Bearer ${localStorage.getItem('token')}`,
      },
      body: JSON.stringify({ conversation_id: conversationId, content }),
    })
    return response.json()
  },

  delete: async (conversationId: string): Promise<ApiResponse<void>> => {
    const response = await fetch(`${BASE_URL}/conversations/delete`, {
      method: 'POST',
      headers: { 
        'Content-Type': 'application/json',
        Authorization: `Bearer ${localStorage.getItem('token')}`,
      },
      body: JSON.stringify({ conversation_id: conversationId }),
    })
    return response.json()
  },

  updateTitle: async (conversationId: string, title: string): Promise<ApiResponse<{ conversationId: string; title: string }>> => {
    const response = await fetch(`${BASE_URL}/conversations/update-title`, {
      method: 'POST',
      headers: { 
        'Content-Type': 'application/json',
        Authorization: `Bearer ${localStorage.getItem('token')}`,
      },
      body: JSON.stringify({ conversation_id: conversationId, title }),
    })
    return response.json()
  },
}

export const configApi = {
  get: async (key: string): Promise<ApiResponse<{ key: string; value: string; description: string }>> => {
    const response = await fetch(`${BASE_URL}/config/${key}`, {
      method: 'GET',
      headers: {
        Authorization: `Bearer ${localStorage.getItem('token')}`,
      },
    })
    return response.json()
  },

  getValue: async (key: string): Promise<ApiResponse<string>> => {
    const response = await fetch(`${BASE_URL}/config/${key}/value`, {
      method: 'GET',
      headers: {
        Authorization: `Bearer ${localStorage.getItem('token')}`,
      },
    })
    return response.json()
  },

  set: async (key: string, value: string, description?: string): Promise<ApiResponse<void>> => {
    const response = await fetch(`${BASE_URL}/config`, {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
        Authorization: `Bearer ${localStorage.getItem('token')}`,
      },
      body: JSON.stringify({ key, value, description }),
    })
    return response.json()
  },

  list: async (): Promise<ApiResponse<Array<{ key: string; value: string; description: string }>>> => {
    const response = await fetch(`${BASE_URL}/configs`, {
      method: 'GET',
      headers: {
        Authorization: `Bearer ${localStorage.getItem('token')}`,
      },
    })
    return response.json()
  },

  delete: async (key: string): Promise<ApiResponse<void>> => {
    const response = await fetch(`${BASE_URL}/config/${key}`, {
      method: 'DELETE',
      headers: {
        Authorization: `Bearer ${localStorage.getItem('token')}`,
      },
    })
    return response.json()
  },
}
