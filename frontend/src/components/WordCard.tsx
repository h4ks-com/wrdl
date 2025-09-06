import { useState } from 'react'
import { useWordStore } from '../stores/wordStore'
import { Word } from '../types'
import { Edit, Trash2, Plus } from 'lucide-react'
import AddExampleModal from './AddExampleModal'
import AddTranslationModal from './AddTranslationModal'

interface WordCardProps {
  word: Word
}

function WordCard({ word }: WordCardProps) {
  const [showAddExample, setShowAddExample] = useState(false)
  const [showAddTranslation, setShowAddTranslation] = useState(false)
  const [isEditing, setIsEditing] = useState(false)
  const [editData, setEditData] = useState({
    word: word.word,
    definition: word.definition,
  })

  const { updateWord, deleteWord } = useWordStore()

  const handleSaveEdit = async () => {
    try {
      await updateWord(word.id, editData)
      setIsEditing(false)
    } catch (error) {
      console.error('Failed to update word:', error)
    }
  }

  const handleDelete = async () => {
    if (window.confirm('Are you sure you want to delete this word?')) {
      try {
        await deleteWord(word.id)
      } catch (error) {
        console.error('Failed to delete word:', error)
      }
    }
  }

  const formatDate = (dateString: string) => {
    return new Date(dateString).toLocaleDateString()
  }

  return (
    <div className="word-card">
      <div className="word-header">
        <div>
          {isEditing ? (
            <input
              value={editData.word}
              onChange={(e) => setEditData(prev => ({ ...prev, word: e.target.value }))}
              className="word-title"
              style={{
                border: '1px solid #ddd',
                padding: '5px',
                borderRadius: '3px',
                fontSize: '24px',
                fontWeight: 'bold',
                color: '#667eea',
                width: '100%',
                marginBottom: '10px'
              }}
            />
          ) : (
            <h3 className="word-title">{word.word}</h3>
          )}
        </div>
        <div className="word-actions">
          <button
            className="btn btn-small btn-secondary"
            onClick={() => setIsEditing(!isEditing)}
          >
            <Edit size={12} />
          </button>
          <button
            className="btn btn-small btn-danger"
            onClick={handleDelete}
          >
            <Trash2 size={12} />
          </button>
        </div>
      </div>

      {isEditing ? (
        <textarea
          value={editData.definition}
          onChange={(e) => setEditData(prev => ({ ...prev, definition: e.target.value }))}
          rows={3}
          style={{
            width: '100%',
            border: '1px solid #ddd',
            padding: '8px',
            borderRadius: '3px',
            resize: 'vertical',
            marginBottom: '10px'
          }}
          placeholder="Definition..."
        />
      ) : (
        <p className="word-definition">{word.definition}</p>
      )}

      <div className="word-meta">
        <span>Searched: {word.search_count} times</span>
        <span>Added: {formatDate(word.created_at)}</span>
      </div>

      {isEditing && (
        <div style={{ display: 'flex', gap: '10px', marginBottom: '15px' }}>
          <button className="btn btn-small" onClick={handleSaveEdit}>
            Save
          </button>
          <button
            className="btn btn-small btn-secondary"
            onClick={() => {
              setIsEditing(false)
              setEditData({ word: word.word, definition: word.definition })
            }}
          >
            Cancel
          </button>
        </div>
      )}

      {word.examples && word.examples.length > 0 && (
        <div className="word-examples">
          <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
            <h4>Examples</h4>
            <button
              className="btn btn-small btn-secondary"
              onClick={() => setShowAddExample(true)}
            >
              <Plus size={12} />
            </button>
          </div>
          {word.examples.map(example => (
            <div key={example.id} className="example">
              <div className="example-sentence">"{example.sentence}"</div>
              {example.context && (
                <div className="example-context">{example.context}</div>
              )}
            </div>
          ))}
        </div>
      )}

      {(!word.examples || word.examples.length === 0) && (
        <div style={{ marginTop: '15px' }}>
          <button
            className="btn btn-small btn-secondary"
            onClick={() => setShowAddExample(true)}
          >
            <Plus size={12} /> Add Example
          </button>
        </div>
      )}

      {word.translations && word.translations.length > 0 && (
        <div className="translations">
          <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
            <h4>Translations</h4>
            <button
              className="btn btn-small btn-secondary"
              onClick={() => setShowAddTranslation(true)}
            >
              <Plus size={12} />
            </button>
          </div>
          {word.translations.map(translation => (
            <div key={translation.id} className="translation">
              <span className="translation-lang">{translation.target_language}</span>
              <span>{translation.translation}</span>
              {translation.context && <span className="example-context">({translation.context})</span>}
            </div>
          ))}
        </div>
      )}

      {(!word.translations || word.translations.length === 0) && (
        <div style={{ marginTop: '10px' }}>
          <button
            className="btn btn-small btn-secondary"
            onClick={() => setShowAddTranslation(true)}
          >
            <Plus size={12} /> Add Translation
          </button>
        </div>
      )}

      {showAddExample && (
        <AddExampleModal
          wordId={word.id}
          onClose={() => setShowAddExample(false)}
        />
      )}

      {showAddTranslation && (
        <AddTranslationModal
          wordId={word.id}
          onClose={() => setShowAddTranslation(false)}
        />
      )}
    </div>
  )
}

export default WordCard
