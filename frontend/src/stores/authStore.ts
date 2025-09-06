import { create } from 'zustand'
import { persist } from 'zustand/middleware'
import axios from 'axios'
import { User, AuthResponse, LoginRequest, RegisterRequest } from '../types'

interface AuthState {
  user: User | null
  token: string | null
  isAuthenticated: boolean
  isLoading: boolean
  error: string | null
  login: (credentials: LoginRequest) => Promise<void>
  register: (credentials: RegisterRequest) => Promise<void>
  logout: () => void
  clearError: () => void
  generateAPIToken: () => Promise<string>
}

const API_BASE_URL = import.meta.env.VITE_API_URL || 'http://localhost:8080'

export const useAuthStore = create<AuthState>()(
  persist(
    (set, get) => ({
      user: null,
      token: null,
      isAuthenticated: false,
      isLoading: false,
      error: null,

      login: async (credentials: LoginRequest) => {
        set({ isLoading: true, error: null })

        try {
          const response = await axios.post<AuthResponse>(`${API_BASE_URL}/auth/login`, credentials)
          const { token, user } = response.data

          set({
            user,
            token,
            isAuthenticated: true,
            isLoading: false,
            error: null,
          })

          // Set default authorization header
          axios.defaults.headers.common['Authorization'] = `Bearer ${token}`
        } catch (error: any) {
          set({
            error: error.response?.data?.message || 'Login failed',
            isLoading: false,
          })
          throw error
        }
      },

      register: async (credentials: RegisterRequest) => {
        set({ isLoading: true, error: null })

        try {
          await axios.post(`${API_BASE_URL}/auth/register`, credentials)

          // Auto login after registration
          await get().login(credentials)
        } catch (error: any) {
          set({
            error: error.response?.data?.message || 'Registration failed',
            isLoading: false,
          })
          throw error
        }
      },

      logout: () => {
        delete axios.defaults.headers.common['Authorization']
        set({
          user: null,
          token: null,
          isAuthenticated: false,
          error: null,
        })
      },

      clearError: () => set({ error: null }),

      generateAPIToken: async () => {
        const { token } = get()
        if (!token) throw new Error('Not authenticated')

        try {
          const response = await axios.post(`${API_BASE_URL}/auth/token`, {}, {
            headers: { Authorization: `Bearer ${token}` }
          })

          return response.data.api_token
        } catch (error: any) {
          set({ error: error.response?.data?.message || 'Failed to generate API token' })
          throw error
        }
      },
    }),
    {
      name: 'auth-storage',
      partialize: (state) => ({
        user: state.user,
        token: state.token,
        isAuthenticated: state.isAuthenticated,
      }),
      onRehydrateStorage: () => (state) => {
        if (state?.token) {
          axios.defaults.headers.common['Authorization'] = `Bearer ${state.token}`
        }
      },
    }
  )
)
