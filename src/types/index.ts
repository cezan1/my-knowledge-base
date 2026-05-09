export interface Source {
  id: string
  name: string
  type: string
  size: number
  date: string
  content: string
  source?: string
  chunkCount?: number
  tokenCount?: number
  status?: 'uploading' | 'processing' | 'completed' | 'error'
  progress?: number
}

export interface DocumentMetadata {
  documentId: string
  fileName: string
  fileType: string
  fileSize: number
  chunkCount: number
  tokenCount: number
  indexedAt: string
  source: string
}

export interface Message {
  id: string
  role: 'user' | 'assistant'
  content: string
  citations: string[]
  isThinking?: boolean
  status?: 'idle' | 'searching' | 'thinking' | 'answering' | 'done'
  relatedDocuments?: { id: string; name: string }[]
}

export interface Tool {
  id: string
  name: string
  icon: string
  description: string
}

export interface Conversation {
  id: string
  title: string
  modelName: string
  createdAt: string
  messages: Message[]
}

export interface User {
  id: string
  email: string
  name: string
  avatar?: string
}