import { useState } from 'react'
import { useAuthStore } from '../stores/authStore'
import { Copy, RefreshCw } from 'lucide-react'

interface SettingsModalProps {
  onClose: () => void
}

function SettingsModal({ onClose }: SettingsModalProps) {
  const [apiToken, setApiToken] = useState<string>('')
  const [isGenerating, setIsGenerating] = useState(false)
  const [copied, setCopied] = useState(false)

  const { generateAPIToken, user } = useAuthStore()

  const handleGenerateToken = async () => {
    setIsGenerating(true)
    try {
      const token = await generateAPIToken()
      setApiToken(token)
    } catch (error) {
      console.error('Failed to generate API token:', error)
    } finally {
      setIsGenerating(false)
    }
  }

  const handleCopyToken = async () => {
    if (apiToken) {
      try {
        await navigator.clipboard.writeText(apiToken)
        setCopied(true)
        setTimeout(() => setCopied(false), 2000)
      } catch (error) {
        console.error('Failed to copy token:', error)
      }
    }
  }

  return (
    <div className="modal-overlay" onClick={onClose}>
      <div className="modal" onClick={(e) => e.stopPropagation()}>
        <h2>Settings</h2>

        <div className="settings-section">
          <h3>User Information</h3>
          <p><strong>Email:</strong> {user?.email}</p>
          <p><strong>User ID:</strong> {user?.id}</p>
          <p><strong>Joined:</strong> {user?.created_at ? new Date(user.created_at).toLocaleDateString() : 'N/A'}</p>
        </div>

        <div className="settings-section">
          <h3>API Access</h3>
          <p>Generate an API token to use with the CLI application:</p>

          <div style={{ margin: '15px 0' }}>
            <button
              className="btn"
              onClick={handleGenerateToken}
              disabled={isGenerating}
              style={{ marginBottom: '10px' }}
            >
              <RefreshCw size={16} />
              {isGenerating ? ' Generating...' : ' Generate API Token'}
            </button>
          </div>

          {apiToken && (
            <div>
              <label>Your API Token:</label>
              <div className="api-token">
                {apiToken}
              </div>
              <button
                className="btn btn-secondary btn-small"
                onClick={handleCopyToken}
                style={{ marginTop: '10px' }}
              >
                <Copy size={14} />
                {copied ? ' Copied!' : ' Copy Token'}
              </button>

              <div style={{ marginTop: '15px', padding: '10px', background: '#f7fafc', borderRadius: '5px', fontSize: '14px' }}>
                <strong>CLI Usage:</strong>
                <br />
                Use this token with the CLI by setting the <code>WRDL_API_TOKEN</code> environment variable:
                <br />
                <code>export WRDL_API_TOKEN={apiToken}</code>
              </div>
            </div>
          )}
        </div>

        <div className="modal-actions">
          <button className="btn btn-secondary" onClick={onClose}>
            Close
          </button>
        </div>
      </div>
    </div>
  )
}

export default SettingsModal
