import { create } from 'zustand'
import axios from 'axios'
import { Language, CreateLanguageRequest } from '../types'

interface LanguageState {
  languages: Language[]
  currentLanguage: Language | null
  isLoading: boolean
  error: string | null
  fetchLanguages: () => Promise<void>
  createLanguage: (data: CreateLanguageRequest) => Promise<Language>
  updateLanguage: (id: number, data: Partial<CreateLanguageRequest>) => Promise<Language>
  deleteLanguage: (id: number) => Promise<void>
  setCurrentLanguage: (language: Language) => void
  clearError: () => void
}

const API_BASE_URL = import.meta.env.VITE_API_URL || 'http://localhost:8080'

export const useLanguageStore = create<LanguageState>()((set) => ({
  languages: [],
  currentLanguage: null,
  isLoading: false,
  error: null,

  fetchLanguages: async () => {
    set({ isLoading: true, error: null })

    try {
      const response = await axios.get(`${API_BASE_URL}/languages`)
      const languages = response.data.languages || []

      set({
        languages,
        isLoading: false,
        currentLanguage: languages.find((lang: Language) => lang.is_active) || languages[0] || null
      })
    } catch (error: any) {
      set({
        error: error.response?.data?.message || 'Failed to fetch languages',
        isLoading: false,
      })
    }
  },

  createLanguage: async (data: CreateLanguageRequest) => {
    set({ isLoading: true, error: null })

    try {
      const response = await axios.post(`${API_BASE_URL}/languages`, data)
      const newLanguage = response.data

      set(state => ({
        languages: [...state.languages, newLanguage],
        isLoading: false,
        currentLanguage: state.currentLanguage || newLanguage
      }))

      return newLanguage
    } catch (error: any) {
      set({
        error: error.response?.data?.message || 'Failed to create language',
        isLoading: false,
      })
      throw error
    }
  },

  updateLanguage: async (id: number, data: Partial<CreateLanguageRequest>) => {
    set({ isLoading: true, error: null })

    try {
      const response = await axios.put(`${API_BASE_URL}/languages/${id}`, data)
      const updatedLanguage = response.data

      set(state => ({
        languages: state.languages.map(lang =>
          lang.id === id ? updatedLanguage : lang
        ),
        isLoading: false,
        currentLanguage: state.currentLanguage?.id === id ? updatedLanguage : state.currentLanguage
      }))

      return updatedLanguage
    } catch (error: any) {
      set({
        error: error.response?.data?.message || 'Failed to update language',
        isLoading: false,
      })
      throw error
    }
  },

  deleteLanguage: async (id: number) => {
    set({ isLoading: true, error: null })

    try {
      await axios.delete(`${API_BASE_URL}/languages/${id}`)

      set(state => {
        const newLanguages = state.languages.filter(lang => lang.id !== id)
        return {
          languages: newLanguages,
          isLoading: false,
          currentLanguage: state.currentLanguage?.id === id
            ? (newLanguages[0] || null)
            : state.currentLanguage
        }
      })
    } catch (error: any) {
      set({
        error: error.response?.data?.message || 'Failed to delete language',
        isLoading: false,
      })
      throw error
    }
  },

  setCurrentLanguage: (language: Language) => {
    set({ currentLanguage: language })
  },

  clearError: () => set({ error: null }),
}))
