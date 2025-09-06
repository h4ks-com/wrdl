import { useState, FormEvent } from 'react'
import { useWordStore } from '../stores/wordStore'

interface AddWordModalProps {
  languageId: number
  onClose: () => void
}

function AddWordModal({ languageId, onClose }: AddWordModalProps) {
  const [formData, setFormData] = useState({
    word: '',
    definition: '',
  })

  const { createWord, isLoading, error } = useWordStore()

  const handleSubmit = async (e: FormEvent) => {
    e.preventDefault()

    try {
      await createWord({
        language_id: languageId,
        ...formData,
      })
      onClose()
    } catch (error) {
      console.error('Failed to create word:', error)
    }
  }

  return (
    <div className="modal-overlay" onClick={onClose}>
      <div className="modal" onClick={(e) => e.stopPropagation()}>
        <h2>Add New Word</h2>

        {error && <div className="error">{error}</div>}

        <form onSubmit={handleSubmit}>
          <div className="form-group">
            <label htmlFor="word">Word</label>
            <input
              id="word"
              type="text"
              value={formData.word}
              onChange={(e) => setFormData(prev => ({ ...prev, word: e.target.value }))}
              required
              disabled={isLoading}
              placeholder="Enter the word..."
            />
          </div>

          <div className="form-group">
            <label htmlFor="definition">Definition</label>
            <textarea
              id="definition"
              value={formData.definition}
              onChange={(e) => setFormData(prev => ({ ...prev, definition: e.target.value }))}
              disabled={isLoading}
              rows={3}
              placeholder="Enter the definition..."
              style={{ width: '100%', padding: '12px', border: '1px solid #ddd', borderRadius: '5px', resize: 'vertical' }}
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
              {isLoading ? 'Adding...' : 'Add Word'}
            </button>
          </div>
        </form>
      </div>
    </div>
  )
}

export default AddWordModal
