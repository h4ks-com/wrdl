import { create } from 'zustand'
import axios from 'axios'
import { Word, WordsResponse, CreateWordRequest, Example, Translation } from '../types'

interface WordFilters {
  languageId?: number
  search?: string
  sort?: 'created_at' | 'updated_at' | 'search_count' | 'word'
  order?: 'asc' | 'desc'
  limit?: number
  offset?: number
}

interface WordState {
  words: Word[]
  total: number
  isLoading: boolean
  error: string | null
  currentFilters: WordFilters
  fetchWords: (filters?: WordFilters) => Promise<void>
  createWord: (data: CreateWordRequest) => Promise<Word>
  updateWord: (id: number, data: Partial<CreateWordRequest>) => Promise<Word>
  deleteWord: (id: number) => Promise<void>
  addExample: (wordId: number, sentence: string, context?: string) => Promise<Example>
  addTranslation: (wordId: number, targetLanguage: string, translation: string, context?: string) => Promise<Translation>
  clearError: () => void
  setFilters: (filters: WordFilters) => void
}

const API_BASE_URL = import.meta.env.VITE_API_URL || 'http://localhost:8080'

export const useWordStore = create<WordState>()((set, get) => ({
  words: [],
  total: 0,
  isLoading: false,
  error: null,
  currentFilters: {},

  fetchWords: async (filters?: WordFilters) => {
    const finalFilters = { ...get().currentFilters, ...filters }
    set({ isLoading: true, error: null, currentFilters: finalFilters })

    try {
      const params = new URLSearchParams()
      if (finalFilters.languageId) params.append('language_id', finalFilters.languageId.toString())
      if (finalFilters.search) params.append('search', finalFilters.search)
      if (finalFilters.sort) params.append('sort', finalFilters.sort)
      if (finalFilters.order) params.append('order', finalFilters.order)
      if (finalFilters.limit) params.append('limit', finalFilters.limit.toString())
      if (finalFilters.offset) params.append('offset', finalFilters.offset.toString())

      const response = await axios.get<WordsResponse>(`${API_BASE_URL}/words?${params}`)

      set({
        words: response.data.words || [],
        total: response.data.total || 0,
        isLoading: false,
      })
    } catch (error: any) {
      set({
        error: error.response?.data?.message || 'Failed to fetch words',
        isLoading: false,
      })
    }
  },

  createWord: async (data: CreateWordRequest) => {
    set({ isLoading: true, error: null })

    try {
      const response = await axios.post(`${API_BASE_URL}/words`, data)
      const newWord = response.data

      set(state => ({
        words: [newWord, ...state.words],
        total: state.total + 1,
        isLoading: false,
      }))

      return newWord
    } catch (error: any) {
      set({
        error: error.response?.data?.message || 'Failed to create word',
        isLoading: false,
      })
      throw error
    }
  },

  updateWord: async (id: number, data: Partial<CreateWordRequest>) => {
    set({ isLoading: true, error: null })

    try {
      const response = await axios.put(`${API_BASE_URL}/words/${id}`, data)
      const updatedWord = response.data

      set(state => ({
        words: state.words.map(word =>
          word.id === id ? updatedWord : word
        ),
        isLoading: false,
      }))

      return updatedWord
    } catch (error: any) {
      set({
        error: error.response?.data?.message || 'Failed to update word',
        isLoading: false,
      })
      throw error
    }
  },

  deleteWord: async (id: number) => {
    set({ isLoading: true, error: null })

    try {
      await axios.delete(`${API_BASE_URL}/words/${id}`)

      set(state => ({
        words: state.words.filter(word => word.id !== id),
        total: Math.max(0, state.total - 1),
        isLoading: false,
      }))
    } catch (error: any) {
      set({
        error: error.response?.data?.message || 'Failed to delete word',
        isLoading: false,
      })
      throw error
    }
  },

  addExample: async (wordId: number, sentence: string, context?: string) => {
    try {
      const response = await axios.post(`${API_BASE_URL}/words/${wordId}/examples`, {
        sentence,
        context: context || '',
      })
      const newExample = response.data

      set(state => ({
        words: state.words.map(word =>
          word.id === wordId
            ? {
                ...word,
                examples: [...(word.examples || []), newExample]
              }
            : word
        ),
      }))

      return newExample
    } catch (error: any) {
      set({ error: error.response?.data?.message || 'Failed to add example' })
      throw error
    }
  },

  addTranslation: async (wordId: number, targetLanguage: string, translation: string, context?: string) => {
    try {
      const response = await axios.post(`${API_BASE_URL}/words/${wordId}/translations`, {
        target_language: targetLanguage,
        translation,
        context: context || '',
      })
      const newTranslation = response.data

      set(state => ({
        words: state.words.map(word =>
          word.id === wordId
            ? {
                ...word,
                translations: [...(word.translations || []), newTranslation]
              }
            : word
        ),
      }))

      return newTranslation
    } catch (error: any) {
      set({ error: error.response?.data?.message || 'Failed to add translation' })
      throw error
    }
  },

  setFilters: (filters: WordFilters) => {
    set({ currentFilters: filters })
  },

  clearError: () => set({ error: null }),
}))
