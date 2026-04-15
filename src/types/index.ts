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
  createdAt: string
}
