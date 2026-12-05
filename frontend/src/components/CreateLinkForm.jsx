import { useState } from 'react'
import { createLink } from '../api.js'

const EXPIRY_PRESETS = [
  { label: 'Never', value: '' },
  { label: '1h', value: '1' },
  { label: '24h', value: '24' },
  { label: '7d', value: '168' },
  { label: '30d', value: '720' },
]

export default function CreateLinkForm({ onCreated, onOpenLink, onCopy, onOpenQr }) {
  const [url, setUrl] = useState('')
  const [alias, setAlias] = useState('')
  const [hours, setHours] = useState('')
  const [showOptions, setShowOptions] = useState(false)
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState('')
  const [created, setCreated] = useState(null)

  async function handleSubmit(e) {
    e.preventDefault()
    setError('')
    setLoading(true)

    const payload = { url: url.trim(), alias: alias.trim() }
    const h = parseInt(hours, 10)
    if (h > 0) payload.expires_in_hours = h

    try {
      const link = await createLink(payload)
      setCreated(link)
      setUrl('')
      setAlias('')
      onCreated(link)
    } catch (err) {
      setError(err.message)
    } finally {
      setLoading(false)
    }
  }

  return (
    <section className="hero">
      <h1 className="hero-title">Shorten a link</h1>

      <form onSubmit={handleSubmit}>
        <div className="hero-form">
          <div className="hero-row">
            <input
              className="hero-input"
              type="url"
              required
              aria-label="Long URL"
              placeholder="Paste a long link"
              value={url}
              onChange={(e) => setUrl(e.target.value)}
            />
            <button type="submit" className="btn-primary" disabled={loading}>
              {loading ? 'Shortening…' : 'Shorten'}
            </button>
          </div>
        </div>

        <div className="options-bar">
          <button
            type="button"
            className="text-toggle"
            onClick={() => setShowOptions((v) => !v)}
            aria-expanded={showOptions}
          >
            <svg
              width="14"
              height="14"
              viewBox="0 0 24 24"
              fill="none"
              stroke="currentColor"
              strokeWidth="2"
              style={{
                transform: showOptions ? 'rotate(90deg)' : 'rotate(0deg)',
                transition: 'transform 0.15s ease',
              }}
            >
              <path d="M9 18l6-6-6-6" />
            </svg>
            Options
          </button>
        </div>

        {showOptions && (
          <div className="options-panel">
            <div>
              <label className="opt-label" htmlFor="alias">
                Alias
              </label>
              <div className="input-box">
                <span className="input-prefix">/</span>
                <input
                  id="alias"
                  className="input-clean mono"
                  placeholder="my-link"
                  value={alias}
                  onChange={(e) => setAlias(e.target.value)}
                />
              </div>
            </div>

            <div>
              <label className="opt-label" htmlFor="hours">
                Expires after
              </label>
              <div className="expiry-presets">
                {EXPIRY_PRESETS.map((p) => (
                  <button
                    key={p.label}
                    type="button"
                    className={`chip ${hours === p.value ? 'active' : ''}`}
                    onClick={() => setHours(p.value)}
                  >
                    {p.label}
                  </button>
                ))}
              </div>
            </div>
          </div>
        )}
      </form>

      {error && <div className="error-msg">{error}</div>}

      {created && (
        <div className="result-card">
          <a
            className="result-url"
            href={created.short_url}
            target="_blank"
            rel="noopener noreferrer"
          >
            {created.short_url}
          </a>
          <div className="btn-row">
            <button type="button" className="btn-ghost" onClick={() => onCopy(created.short_url)}>
              Copy
            </button>
            <button type="button" className="btn-ghost" onClick={() => onOpenQr(created)}>
              QR
            </button>
            <button type="button" className="btn-ghost" onClick={() => onOpenLink(created.code)}>
              Stats →
            </button>
          </div>
        </div>
      )}
    </section>
  )
}
