import { useState, FormEvent } from 'react'
import { useWordStore } from '../stores/wordStore'

interface AddTranslationModalProps {
  wordId: number
  onClose: () => void
}

function AddTranslationModal({ wordId, onClose }: AddTranslationModalProps) {
  const [formData, setFormData] = useState({
    targetLanguage: '',
    translation: '',
    context: '',
  })
  const [isLoading, setIsLoading] = useState(false)

  const { addTranslation, error } = useWordStore()

  const commonLanguages = [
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

  const handleSubmit = async (e: FormEvent) => {
    e.preventDefault()
    setIsLoading(true)

    try {
      await addTranslation(wordId, formData.targetLanguage, formData.translation, formData.context)
      onClose()
    } catch (error) {
      console.error('Failed to add translation:', error)
    } finally {
      setIsLoading(false)
    }
  }

  return (
    <div className="modal-overlay" onClick={onClose}>
      <div className="modal" onClick={(e) => e.stopPropagation()}>
        <h2>Add Translation</h2>

        {error && <div className="error">{error}</div>}

        <form onSubmit={handleSubmit}>
          <div className="form-group">
            <label htmlFor="targetLanguage">Target Language</label>
            <select
              id="targetLanguage"
              value={formData.targetLanguage}
              onChange={(e) => setFormData(prev => ({ ...prev, targetLanguage: e.target.value }))}
              required
              disabled={isLoading}
            >
              <option value="">Select a language</option>
              {commonLanguages.map(lang => (
                <option key={lang.code} value={lang.code}>
                  {lang.name} ({lang.code})
                </option>
              ))}
            </select>
          </div>

          <div className="form-group">
            <label htmlFor="translation">Translation</label>
            <input
              id="translation"
              type="text"
              value={formData.translation}
              onChange={(e) => setFormData(prev => ({ ...prev, translation: e.target.value }))}
              required
              disabled={isLoading}
              placeholder="Enter the translation..."
            />
          </div>

          <div className="form-group">
            <label htmlFor="context">Context (optional)</label>
            <input
              id="context"
              type="text"
              value={formData.context}
              onChange={(e) => setFormData(prev => ({ ...prev, context: e.target.value }))}
              disabled={isLoading}
              placeholder="e.g., formal, slang, regional..."
            />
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
              {isLoading ? 'Adding...' : 'Add Translation'}
            </button>
          </div>
        </form>
      </div>
    </div>
  )
}

export default AddTranslationModal
