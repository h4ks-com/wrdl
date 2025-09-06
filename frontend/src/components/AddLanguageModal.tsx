import { useState, FormEvent } from 'react'
import { useLanguageStore } from '../stores/languageStore'

interface AddLanguageModalProps {
  onClose: () => void
}

function AddLanguageModal({ onClose }: AddLanguageModalProps) {
  const [formData, setFormData] = useState({
    code: '',
    name: '',
    is_active: true,
  })

  const { createLanguage, isLoading, error } = useLanguageStore()

  const handleSubmit = async (e: FormEvent) => {
    e.preventDefault()

    try {
      await createLanguage(formData)
      onClose()
    } catch (error) {
      console.error('Failed to create language:', error)
    }
  }

  const commonLanguages = [
    { code: 'en', name: 'English' },
    { code: 'es', name: 'Spanish' },
    { code: 'fr', name: 'French' },
    { code: 'de', name: 'German' },
    { code: 'it', name: 'Italian' },
    { code: 'pt', name: 'Portuguese' },
    { code: 'ru', name: 'Russian' },
    { code: 'ja', name: 'Japanese' },
    { code: 'ko', name: 'Korean' },
    { code: 'zh', name: 'Chinese' },
    { code: 'ar', name: 'Arabic' },
    { code: 'hi', name: 'Hindi' },
  ]

  const handleLanguageSelect = (lang: typeof commonLanguages[0]) => {
    setFormData(prev => ({
      ...prev,
      code: lang.code,
      name: lang.name,
    }))
  }

  return (
    <div className="modal-overlay" onClick={onClose}>
      <div className="modal" onClick={(e) => e.stopPropagation()}>
        <h2>Add New Language</h2>

        {error && <div className="error">{error}</div>}

        <div style={{ marginBottom: '20px' }}>
          <h4 style={{ marginBottom: '10px' }}>Common Languages:</h4>
          <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fit, minmax(120px, 1fr))', gap: '5px' }}>
            {commonLanguages.map(lang => (
              <button
                key={lang.code}
                type="button"
                className="btn btn-secondary btn-small"
                onClick={() => handleLanguageSelect(lang)}
                style={{ fontSize: '12px', padding: '5px 8px' }}
              >
                {lang.name} ({lang.code})
              </button>
            ))}
          </div>
        </div>

        <form onSubmit={handleSubmit}>
          <div className="form-group">
            <label htmlFor="code">Language Code</label>
            <input
              id="code"
              type="text"
              value={formData.code}
              onChange={(e) => setFormData(prev => ({ ...prev, code: e.target.value.toLowerCase() }))}
              required
              disabled={isLoading}
              placeholder="e.g., en, es, fr"
              maxLength={10}
            />
          </div>

          <div className="form-group">
            <label htmlFor="name">Language Name</label>
            <input
              id="name"
              type="text"
              value={formData.name}
              onChange={(e) => setFormData(prev => ({ ...prev, name: e.target.value }))}
              required
              disabled={isLoading}
              placeholder="e.g., English, Spanish, French"
            />
          </div>

          <div className="form-group">
            <label>
              <input
                type="checkbox"
                checked={formData.is_active}
                onChange={(e) => setFormData(prev => ({ ...prev, is_active: e.target.checked }))}
                disabled={isLoading}
              />
              {' '}Active
            </label>
          </div>

          <div className="modal-actions">
            <button
              type="button"
              className="btn btn-secondary"
              onClick={onClose}
              disabled={isLoading}
            >
              Cancel
            </button>
            <button
              type="submit"
              className="btn"
              disabled={isLoading}
            >
              {isLoading ? 'Adding...' : 'Add Language'}
            </button>
          </div>
        </form>
      </div>
    </div>
  )
}

export default AddLanguageModal
