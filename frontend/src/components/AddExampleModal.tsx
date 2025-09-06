import { useState, FormEvent } from 'react'
import { useWordStore } from '../stores/wordStore'

interface AddExampleModalProps {
  wordId: number
  onClose: () => void
}

function AddExampleModal({ wordId, onClose }: AddExampleModalProps) {
  const [formData, setFormData] = useState({
    sentence: '',
    context: '',
  })
  const [isLoading, setIsLoading] = useState(false)

  const { addExample, error } = useWordStore()

  const handleSubmit = async (e: FormEvent) => {
    e.preventDefault()
    setIsLoading(true)

    try {
      await addExample(wordId, formData.sentence, formData.context)
      onClose()
    } catch (error) {
      console.error('Failed to add example:', error)
    } finally {
      setIsLoading(false)
    }
  }

  return (
    <div className="modal-overlay" onClick={onClose}>
      <div className="modal" onClick={(e) => e.stopPropagation()}>
        <h2>Add Example</h2>

        {error && <div className="error">{error}</div>}

        <form onSubmit={handleSubmit}>
          <div className="form-group">
            <label htmlFor="sentence">Example Sentence</label>
            <textarea
              id="sentence"
              value={formData.sentence}
              onChange={(e) => setFormData(prev => ({ ...prev, sentence: e.target.value }))}
              required
              disabled={isLoading}
              rows={3}
              placeholder="Enter an example sentence..."
              style={{ width: '100%', padding: '12px', border: '1px solid #ddd', borderRadius: '5px', resize: 'vertical' }}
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
              placeholder="e.g., formal, casual, literary..."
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
              {isLoading ? 'Adding...' : 'Add Example'}
            </button>
          </div>
        </form>
      </div>
    </div>
  )
}

export default AddExampleModal
