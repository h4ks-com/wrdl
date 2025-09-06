import { useEffect, useState } from 'react'
import { useAuthStore } from '../stores/authStore'
import { useLanguageStore } from '../stores/languageStore'
import { useWordStore } from '../stores/wordStore'
import WordCard from './WordCard'
import AddWordModal from './AddWordModal'
import AddLanguageModal from './AddLanguageModal'
import SettingsModal from './SettingsModal'
import { Search, Plus, Settings, LogOut } from 'lucide-react'

function Dashboard() {
  const [searchTerm, setSearchTerm] = useState('')
  const [sortBy, setSortBy] = useState<'created_at' | 'updated_at' | 'search_count' | 'word'>('created_at')
  const [sortOrder, setSortOrder] = useState<'asc' | 'desc'>('desc')
  const [showAddWord, setShowAddWord] = useState(false)
  const [showAddLanguage, setShowAddLanguage] = useState(false)
  const [showSettings, setShowSettings] = useState(false)
  const [currentPage, setCurrentPage] = useState(0)
  const itemsPerPage = 20

  const { user, logout } = useAuthStore()
  const { languages, currentLanguage, fetchLanguages, setCurrentLanguage } = useLanguageStore()
  const { words, total, isLoading, fetchWords, setFilters } = useWordStore()

  useEffect(() => {
    fetchLanguages()
  }, [fetchLanguages])

  useEffect(() => {
    if (currentLanguage) {
      const filters = {
        languageId: currentLanguage.id,
        search: searchTerm || undefined,
        sort: sortBy,
        order: sortOrder,
        limit: itemsPerPage,
        offset: currentPage * itemsPerPage,
      }
      setFilters(filters)
      fetchWords(filters)
    }
  }, [currentLanguage, searchTerm, sortBy, sortOrder, currentPage, fetchWords, setFilters])

  const handleSearch = (e: React.FormEvent) => {
    e.preventDefault()
    setCurrentPage(0)
    if (currentLanguage) {
      const filters = {
        languageId: currentLanguage.id,
        search: searchTerm || undefined,
        sort: sortBy,
        order: sortOrder,
        limit: itemsPerPage,
        offset: 0,
      }
      setFilters(filters)
      fetchWords(filters)
    }
  }

  const handleSortChange = (newSort: typeof sortBy) => {
    setSortBy(newSort)
    setCurrentPage(0)
  }

  const handleOrderChange = (newOrder: typeof sortOrder) => {
    setSortOrder(newOrder)
    setCurrentPage(0)
  }

  const totalPages = Math.ceil(total / itemsPerPage)

  return (
    <div className="container">
      <header className="header">
        <h1>WRDL</h1>
        <div className="header-actions">
          <select
            className="language-selector"
            value={currentLanguage?.id || ''}
            onChange={(e) => {
              const langId = parseInt(e.target.value)
              const language = languages.find(l => l.id === langId)
              if (language) setCurrentLanguage(language)
            }}
          >
            <option value="">Select Language</option>
            {languages.map(lang => (
              <option key={lang.id} value={lang.id}>
                {lang.name} ({lang.code})
              </option>
            ))}
          </select>
          <button className="btn btn-secondary" onClick={() => setShowAddLanguage(true)}>
            Add Language
          </button>
          <button className="btn btn-secondary" onClick={() => setShowSettings(true)}>
            <Settings size={16} />
          </button>
          <span>Hello, {user?.email}</span>
          <button className="btn btn-secondary" onClick={logout}>
            <LogOut size={16} />
          </button>
        </div>
      </header>

      {currentLanguage && (
        <>
          <div className="search-bar">
            <form onSubmit={handleSearch} style={{ display: 'flex', gap: '10px', width: '100%' }}>
              <div style={{ position: 'relative', flex: 1 }}>
                <Search size={20} style={{ position: 'absolute', left: '12px', top: '50%', transform: 'translateY(-50%)', color: '#999' }} />
                <input
                  type="text"
                  placeholder="Search words..."
                  value={searchTerm}
                  onChange={(e) => setSearchTerm(e.target.value)}
                  style={{ paddingLeft: '40px' }}
                />
              </div>
              <button type="submit" className="btn">Search</button>
            </form>
            <div className="filters">
              <select value={sortBy} onChange={(e) => handleSortChange(e.target.value as typeof sortBy)}>
                <option value="created_at">Date Added</option>
                <option value="updated_at">Last Modified</option>
                <option value="search_count">Search Count</option>
                <option value="word">Alphabetical</option>
              </select>
              <select value={sortOrder} onChange={(e) => handleOrderChange(e.target.value as typeof sortOrder)}>
                <option value="desc">Descending</option>
                <option value="asc">Ascending</option>
              </select>
              <button className="btn" onClick={() => setShowAddWord(true)}>
                <Plus size={16} /> Add Word
              </button>
            </div>
          </div>

          {isLoading ? (
            <div className="loading">Loading words...</div>
          ) : words.length === 0 ? (
            <div className="empty-state">
              <h3>No words found</h3>
              <p>Start building your vocabulary by adding your first word!</p>
              <button className="btn" onClick={() => setShowAddWord(true)}>
                <Plus size={16} /> Add Your First Word
              </button>
            </div>
          ) : (
            <>
              <div className="words-grid">
                {words.map(word => (
                  <WordCard key={word.id} word={word} />
                ))}
              </div>

              {totalPages > 1 && (
                <div className="pagination">
                  <button
                    className="btn btn-secondary"
                    onClick={() => setCurrentPage(p => Math.max(0, p - 1))}
                    disabled={currentPage === 0}
                  >
                    Previous
                  </button>
                  <span>
                    Page {currentPage + 1} of {totalPages}
                  </span>
                  <button
                    className="btn btn-secondary"
                    onClick={() => setCurrentPage(p => Math.min(totalPages - 1, p + 1))}
                    disabled={currentPage === totalPages - 1}
                  >
                    Next
                  </button>
                </div>
              )}
            </>
          )}
        </>
      )}

      {!currentLanguage && languages.length === 0 && (
        <div className="empty-state">
          <h3>Welcome to WRDL!</h3>
          <p>Start by adding your first language to begin building your vocabulary.</p>
          <button className="btn" onClick={() => setShowAddLanguage(true)}>
            Add Your First Language
          </button>
        </div>
      )}

      {showAddWord && currentLanguage && (
        <AddWordModal
          languageId={currentLanguage.id}
          onClose={() => setShowAddWord(false)}
        />
      )}

      {showAddLanguage && (
        <AddLanguageModal onClose={() => setShowAddLanguage(false)} />
      )}

      {showSettings && (
        <SettingsModal onClose={() => setShowSettings(false)} />
      )}
    </div>
  )
}

export default Dashboard
