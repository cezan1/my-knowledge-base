export interface Source {
  id: string
  name: string
  type: string
  size: string
  date: string
}

export interface Message {
  id: string
  role: 'user' | 'assistant'
  content: string
  citations: string[]
  isThinking?: boolean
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
  name: string
  email: string
}