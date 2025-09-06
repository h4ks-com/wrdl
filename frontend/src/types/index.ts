export interface User {
  id: number
  email: string
  created_at: string
  updated_at: string
}

export interface Language {
  id: number
  user_id: number
  code: string
  name: string
  is_active: boolean
  created_at: string
  updated_at: string
}

export interface Word {
  id: number
  user_id: number
  language_id: number
  language?: Language
  word: string
  definition: string
  search_count: number
  examples?: Example[]
  translations?: Translation[]
  created_at: string
  updated_at: string
}

export interface Example {
  id: number
  word_id: number
  sentence: string
  context: string
  created_at: string
  updated_at: string
}

export interface Translation {
  id: number
  word_id: number
  target_language: string
  translation: string
  context: string
  created_at: string
  updated_at: string
}

export interface AuthResponse {
  token: string
  user: User
}

export interface LoginRequest {
  email: string
  password: string
}

export interface RegisterRequest {
  email: string
  password: string
}

export interface CreateWordRequest {
  language_id: number
  word: string
  definition: string
}

export interface CreateLanguageRequest {
  code: string
  name: string
  is_active?: boolean
}

export interface WordsResponse {
  words: Word[]
  total: number
}
