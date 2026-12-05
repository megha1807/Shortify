import { useEffect, useRef, useState } from 'react'
import { checkHealth } from './api.js'
import CreateLinkForm from './components/CreateLinkForm.jsx'
import RecentLinks from './components/RecentLinks.jsx'
import Analytics from './components/Analytics.jsx'
import QrModal from './components/QrModal.jsx'

const RECENT_KEY = 'shortify.recent'

function loadRecent() {
  try {
    const raw = localStorage.getItem(RECENT_KEY)
    const parsed = raw ? JSON.parse(raw) : []
    return Array.isArray(parsed) ? parsed : []
  } catch {
    return []
  }
}

function parseRoute(pathname) {
  const match = pathname.match(/^\/l\/([^/]+)\/?$/)
  return match ? decodeURIComponent(match[1]) : null
}

export default function App() {
  const [recent, setRecent] = useState(loadRecent)
  const [activeCode, setActiveCode] = useState(() => parseRoute(window.location.pathname))
  const [apiStatus, setApiStatus] = useState('checking')
  const [toast, setToast] = useState('')
  const [qrLink, setQrLink] = useState(null)
  const toastTimer = useRef(null)

  useEffect(() => {
    const onPopState = () => {
      setActiveCode(parseRoute(window.location.pathname))
    }
    window.addEventListener('popstate', onPopState)
    return () => window.removeEventListener('popstate', onPopState)
  }, [])

  useEffect(() => {
    let active = true
    checkHealth()
      .then(() => {
        if (active) setApiStatus('ok')
      })
      .catch(() => {
        if (active) setApiStatus('down')
      })
    return () => {
      active = false
    }
  }, [])

  function navigate(path) {
    if (window.location.pathname !== path) {
      window.history.pushState({}, '', path)
    }
    setActiveCode(parseRoute(path))
  }

  function handleCreated(link) {
    setRecent((prev) => {
      const next = [
        { code: link.code, short_url: link.short_url, original_url: link.original_url },
        ...prev.filter((item) => item.code !== link.code),
      ].slice(0, 10)
      try {
        localStorage.setItem(RECENT_KEY, JSON.stringify(next))
      } catch {
        // ignore storage errors
      }
      return next
    })
  }

  async function handleCopy(text) {
    try {
      await navigator.clipboard.writeText(text)
      setToast('Copied to clipboard')
      if (toastTimer.current) clearTimeout(toastTimer.current)
      toastTimer.current = setTimeout(() => setToast(''), 2000)
    } catch {
      setToast('Could not copy')
    }
  }

  return (
    <div className="page">
      <header className="header">
        <button type="button" className="brand" onClick={() => navigate('/')}>
          <span className="brand-dot" aria-hidden="true">
            <svg width="13" height="13" viewBox="0 0 16 16" fill="none">
              <path
                d="M6.5 9.5L9.5 6.5M5.2 7.2L3.8 8.6a2.5 2.5 0 003.6 3.6l1.4-1.4M10.8 8.8l1.4-1.4a2.5 2.5 0 00-3.6-3.6L7.2 5.2"
                stroke="currentColor"
                strokeWidth="1.7"
                strokeLinecap="round"
              />
            </svg>
          </span>
          Shortify
        </button>

        <div className="health-badge" title="Live /health check">
          <span
            className={`health-light ${apiStatus === 'ok' ? 'ok' : apiStatus === 'down' ? 'down' : ''}`}
          />
          <span>{apiStatus === 'ok' ? 'api:8080' : apiStatus === 'down' ? 'offline' : '…'}</span>
        </div>
      </header>

      <main className="main">
        {activeCode ? (
          <Analytics
            code={activeCode}
            onBack={() => navigate('/')}
            onCopy={handleCopy}
            onOpenQr={setQrLink}
          />
        ) : (
          <>
            <CreateLinkForm
              onCreated={handleCreated}
              onOpenLink={(code) => navigate(`/l/${encodeURIComponent(code)}`)}
              onCopy={handleCopy}
              onOpenQr={setQrLink}
            />
            <RecentLinks
              recent={recent}
              onOpenLink={(code) => navigate(`/l/${encodeURIComponent(code)}`)}
              onCopy={handleCopy}
              onOpenQr={setQrLink}
            />
          </>
        )}
      </main>

      {toast && (
        <div className="toast" role="status" aria-live="polite">
          <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2.4">
            <path d="M20 6L9 17l-5-5" />
          </svg>
          {toast}
        </div>
      )}

      <QrModal link={qrLink} onClose={() => setQrLink(null)} onCopy={handleCopy} />
    </div>
  )
}
