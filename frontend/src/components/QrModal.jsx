import { useEffect, useState } from 'react'
import QRCode from 'qrcode'

export default function QrModal({ link, onClose, onCopy }) {
  const [dataUrl, setDataUrl] = useState('')

  useEffect(() => {
    if (!link) return
    let active = true
    QRCode.toDataURL(link.short_url, {
      width: 220,
      margin: 1,
      color: { dark: '#111827', light: '#ffffff' },
    })
      .then((url) => {
        if (active) setDataUrl(url)
      })
      .catch(() => {
        if (active) setDataUrl('')
      })
    return () => {
      active = false
    }
  }, [link])

  useEffect(() => {
    function onKey(e) {
      if (e.key === 'Escape') onClose()
    }
    window.addEventListener('keydown', onKey)
    return () => window.removeEventListener('keydown', onKey)
  }, [onClose])

  if (!link) return null

  return (
    <div className="modal-backdrop" onClick={onClose}>
      <div className="modal" onClick={(e) => e.stopPropagation()} role="dialog" aria-modal="true">
        <div className="modal-head">
          <span className="modal-title">/{link.code}</span>
          <button type="button" className="btn-ghost" onClick={onClose} aria-label="Close">
            <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2">
              <path d="M18 6L6 18M6 6l12 12" />
            </svg>
          </button>
        </div>

        <div className="qr-frame">
          {dataUrl ? (
            <img src={dataUrl} alt={`QR code for ${link.short_url}`} />
          ) : (
            <span className="skeleton" style={{ width: 200, height: 200 }} />
          )}
        </div>

        <div className="modal-actions">
          <button type="button" className="btn-ghost" onClick={() => onCopy(link.short_url)}>
            Copy link
          </button>
          {dataUrl && (
            <a className="btn-ghost" href={dataUrl} download={`shortify-${link.code}.png`}>
              Download PNG
            </a>
          )}
        </div>
      </div>
    </div>
  )
}
