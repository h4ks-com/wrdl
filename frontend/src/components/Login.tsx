import { useState, FormEvent } from 'react'
import { useAuthStore } from '../stores/authStore'

function Login() {
  const [isRegistering, setIsRegistering] = useState(false)
  const [formData, setFormData] = useState({
    email: '',
    password: '',
  })

  const { login, register, isLoading, error, clearError } = useAuthStore()

  const handleSubmit = async (e: FormEvent) => {
    e.preventDefault()
    clearError()

    try {
      if (isRegistering) {
        await register(formData)
      } else {
        await login(formData)
      }
    } catch (error) {
      // Error is handled in store
    }
  }

  const handleInputChange = (field: string, value: string) => {
    setFormData(prev => ({ ...prev, [field]: value }))
  }

  return (
    <div className="auth-container">
      <form className="auth-form" onSubmit={handleSubmit}>
        <h1>{isRegistering ? 'Register' : 'Login'}</h1>

        {error && <div className="error">{error}</div>}

        <div className="form-group">
          <label htmlFor="email">Email</label>
          <input
            id="email"
            type="email"
            value={formData.email}
            onChange={(e) => handleInputChange('email', e.target.value)}
            required
            disabled={isLoading}
          />
        </div>

        <div className="form-group">
          <label htmlFor="password">Password</label>
          <input
            id="password"
            type="password"
            value={formData.password}
            onChange={(e) => handleInputChange('password', e.target.value)}
            required
            disabled={isLoading}
            minLength={6}
          />
        </div>

        <button
          type="submit"
          className="btn"
          disabled={isLoading}
          style={{ width: '100%', marginBottom: '20px' }}
        >
          {isLoading ? 'Please wait...' : (isRegistering ? 'Register' : 'Login')}
        </button>

        <button
          type="button"
          className="btn btn-secondary"
          style={{ width: '100%' }}
          onClick={() => {
            setIsRegistering(!isRegistering)
            clearError()
          }}
          disabled={isLoading}
        >
          {isRegistering ? 'Already have an account? Login' : "Don't have an account? Register"}
        </button>
      </form>
    </div>
  )
}

export default Login
