import { useEffect, useState } from 'react'
import { getLink } from '../api.js'

export default function RecentLinks({ recent, onOpenLink, onCopy, onOpenQr }) {
  const [counts, setCounts] = useState({})
  const [loadingMap, setLoadingMap] = useState({})
  const [lookup, setLookup] = useState('')

  useEffect(() => {
    if (recent.length === 0) return
    let active = true

    const initLoading = {}
    recent.forEach((item) => {
      initLoading[item.code] = true
    })
    setLoadingMap(initLoading)

    recent.forEach((item) => {
      getLink(item.code)
        .then((data) => {
          if (!active) return
          setCounts((prev) => ({ ...prev, [item.code]: data.click_count }))
        })
        .catch(() => {
          // link may have been deleted or expired
        })
        .finally(() => {
          if (!active) return
          setLoadingMap((prev) => ({ ...prev, [item.code]: false }))
        })
    })

    return () => {
      active = false
    }
  }, [recent])

  function handleLookup(e) {
    e.preventDefault()
    const clean = lookup.trim().replace(/^\/+/, '')
    if (clean) {
      setLookup('')
      onOpenLink(clean)
    }
  }

  return (
    <section>
      <div className="section-head">
        <h2 className="section-title">Your links</h2>
        <form className="lookup-inline" onSubmit={handleLookup}>
          <div className="input-box">
            <input
              className="input-clean mono"
              placeholder="Look up code"
              aria-label="Look up short code"
              value={lookup}
              onChange={(e) => setLookup(e.target.value)}
            />
          </div>
          <button type="submit" className="btn-ghost">
            Go
          </button>
        </form>
      </div>

      {recent.length === 0 ? (
        <div className="links-list">
          <div className="link-row" style={{ color: 'var(--ink-secondary)', fontSize: '14px' }}>
            Links you shorten here will appear in this list with live click counts.
          </div>
        </div>
      ) : (
        <div className="links-list">
          {recent.map((item) => {
            const isLoading = loadingMap[item.code] && counts[item.code] === undefined
            const clickCount = counts[item.code]

            return (
              <div key={item.code} className="link-row">
                <div className="link-main">
                  <div className="link-short-row">
                    <a
                      href={`/l/${item.code}`}
                      className="link-code"
                      onClick={(e) => {
                        e.preventDefault()
                        onOpenLink(item.code)
                      }}
                    >
                      /{item.code}
                    </a>
                  </div>
                  <span className="link-dest" title={item.original_url}>
                    {item.original_url}
                  </span>
                </div>

                <div className="link-actions">
                  {isLoading ? (
                    <span className="skeleton" style={{ width: 64, height: 24 }} />
                  ) : clickCount !== undefined ? (
                    <span className="clicks-pill">
                      {clickCount} {clickCount === 1 ? 'click' : 'clicks'}
                    </span>
                  ) : null}

                  <button
                    type="button"
                    className="btn-ghost"
                    onClick={() => onCopy(item.short_url)}
                  >
                    Copy
                  </button>
                  <button type="button" className="btn-ghost" onClick={() => onOpenQr(item)}>
                    QR
                  </button>
                  <button type="button" className="btn-ghost" onClick={() => onOpenLink(item.code)}>
                    Stats →
                  </button>
                </div>
              </div>
            )
          })}
        </div>
      )}
    </section>
  )
}
