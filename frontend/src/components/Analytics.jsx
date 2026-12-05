import { useEffect, useState } from 'react'
import { getAnalytics, getLink } from '../api.js'

const WINDOWS = [7, 30, 90]

function BreakdownCard({ title, items }) {
  const total = items.reduce((sum, item) => sum + item.count, 0)

  return (
    <div className="breakdown-card">
      <h3 className="breakdown-title">{title}</h3>
      <ul className="breakdown-list">
        {items.length === 0 && (
          <li style={{ fontSize: '13px', color: 'var(--ink-muted)' }}>No data yet</li>
        )}
        {items.map((item) => {
          const pct = total > 0 ? Math.round((item.count / total) * 100) : 0
          return (
            <li key={item.name} className="breakdown-row">
              <span className="breakdown-fill" style={{ width: `${pct}%` }} />
              <span className="breakdown-name" title={item.name}>
                {item.name}
              </span>
              <span className="breakdown-count">{item.count}</span>
            </li>
          )
        })}
      </ul>
    </div>
  )
}

function StatsSkeleton() {
  return (
    <div>
      <div className="stats-row">
        {[0, 1, 2].map((i) => (
          <div key={i} className="stat-card">
            <span className="skeleton" style={{ width: 70, height: 14, marginBottom: 8 }} />
            <br />
            <span className="skeleton" style={{ width: 52, height: 30 }} />
          </div>
        ))}
      </div>
      <div className="chart-card">
        <span className="skeleton" style={{ width: 90, height: 16, marginBottom: 14 }} />
        <br />
        <span className="skeleton" style={{ width: '100%', height: 136 }} />
      </div>
      <div className="breakdown-grid">
        {[0, 1, 2].map((i) => (
          <div key={i} className="breakdown-card">
            <span className="skeleton" style={{ width: 80, height: 15, marginBottom: 12 }} />
            <br />
            <span className="skeleton" style={{ width: '100%', height: 54 }} />
          </div>
        ))}
      </div>
    </div>
  )
}

function formatDate(iso) {
  if (!iso) return ''
  try {
    return new Date(iso).toLocaleDateString(undefined, {
      month: 'short',
      day: 'numeric',
      year: 'numeric',
    })
  } catch {
    return iso
  }
}

export default function Analytics({ code, onBack, onCopy, onOpenQr }) {
  const [days, setDays] = useState(7)
  const [tick, setTick] = useState(0)
  const [result, setResult] = useState(null)
  const [hovered, setHovered] = useState(null)

  useEffect(() => {
    if (!code) return
    let cancelled = false

    Promise.all([getAnalytics(code, days), getLink(code)])
      .then(([analytics, link]) => {
        if (!cancelled) {
          setResult({ code, days, tick, data: analytics, link, error: '' })
        }
      })
      .catch((err) => {
        if (!cancelled) {
          setResult({ code, days, tick, data: null, link: null, error: err.message })
        }
      })

    return () => {
      cancelled = true
    }
  }, [code, days, tick])

  const shown = result && result.code === code ? result : null
  const loading = !(shown && shown.days === days && shown.tick === tick)
  const data = shown && shown.data
  const link = shown && shown.link

  const maxCount = data ? Math.max(1, ...data.clicks_per_day.map((d) => d.count)) : 1

  return (
    <div>
      <button type="button" className="back-btn" onClick={onBack}>
        ← All links
      </button>

      <div className="detail-header">
        <div>
          <h1 className="detail-code">/{code}</h1>
          {link ? (
            <>
              <a
                className="detail-dest"
                href={link.original_url}
                target="_blank"
                rel="noopener noreferrer"
              >
                {link.original_url}
              </a>
              <div className="detail-meta">
                <span>Created {formatDate(link.created_at)}</span>
                {link.expires_at && <span>Expires {formatDate(link.expires_at)}</span>}
              </div>
            </>
          ) : loading ? (
            <span className="skeleton" style={{ width: 220, height: 16 }} />
          ) : null}
        </div>

        {link && (
          <div className="btn-row">
            <button type="button" className="btn-ghost" onClick={() => onCopy(link.short_url)}>
              Copy
            </button>
            <button type="button" className="btn-ghost" onClick={() => onOpenQr(link)}>
              QR
            </button>
            <a
              className="btn-ghost"
              href={link.short_url}
              target="_blank"
              rel="noopener noreferrer"
            >
              Visit ↗
            </a>
          </div>
        )}
      </div>

      <div className="toolbar">
        <div className="segmented" role="group" aria-label="Time range">
          {WINDOWS.map((w) => (
            <button
              key={w}
              type="button"
              className={`seg-btn ${days === w ? 'active' : ''}`}
              onClick={() => setDays(w)}
            >
              {w}d
            </button>
          ))}
        </div>

        <button
          type="button"
          className="btn-ghost"
          disabled={loading}
          onClick={() => setTick((t) => t + 1)}
        >
          Refresh
        </button>
      </div>

      {shown && shown.error && !loading && <div className="error-msg">{shown.error}</div>}

      {loading && !data ? (
        <StatsSkeleton />
      ) : data ? (
        <div style={{ opacity: loading ? 0.55 : 1, transition: 'opacity 0.15s ease' }}>
          <div className="stats-row">
            <div className="stat-card">
              <div className="stat-label">Total clicks</div>
              <div className="stat-value">{data.total_clicks.toLocaleString()}</div>
            </div>
            <div className="stat-card">
              <div className="stat-label">Last {data.window_days} days</div>
              <div className="stat-value">{data.clicks_in_window.toLocaleString()}</div>
            </div>
            <div className="stat-card">
              <div className="stat-label">Unique visitors</div>
              <div className="stat-value">{data.unique_visitors.toLocaleString()}</div>
            </div>
          </div>

          <div className="chart-card">
            <div className="chart-top">
              <span className="chart-title">Clicks</span>
              <span className="chart-readout">
                {hovered
                  ? `${hovered.date} · ${hovered.count}`
                  : `${data.clicks_per_day[0].date} — ${data.clicks_per_day[data.clicks_per_day.length - 1].date}`}
              </span>
            </div>

            <div className="chart-bars" onMouseLeave={() => setHovered(null)}>
              {data.clicks_per_day.map((d) => {
                const pct = Math.round((d.count / maxCount) * 100)
                return (
                  <div
                    key={d.date}
                    className="bar-col"
                    onMouseEnter={() => setHovered(d)}
                    title={`${d.date}: ${d.count}`}
                  >
                    <div
                      className={`bar-fill ${d.count === 0 ? 'zero' : ''}`}
                      style={{ height: `${Math.max(pct, 4)}%` }}
                    />
                  </div>
                )
              })}
            </div>

            <div className="chart-axis">
              <span>{data.clicks_per_day[0].date}</span>
              <span>{data.clicks_per_day[data.clicks_per_day.length - 1].date}</span>
            </div>
          </div>

          <div className="breakdown-grid">
            <BreakdownCard title="Referrers" items={data.top_referrers} />
            <BreakdownCard title="Devices" items={data.devices} />
            <BreakdownCard title="Browsers" items={data.browsers} />
          </div>
        </div>
      ) : null}
    </div>
  )
}
