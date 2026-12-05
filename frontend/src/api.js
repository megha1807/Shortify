async function request(path, options) {
  const res = await fetch(path, options)
  let data = null
  try {
    data = await res.json()
  } catch {
    // response had no JSON body
  }
  if (!res.ok) {
    throw new Error((data && data.error) || `Request failed (${res.status})`)
  }
  return data
}

export function checkHealth() {
  return request('/health')
}

export function createLink(payload) {
  return request('/api/v1/links', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(payload),
  })
}

export function getLink(code) {
  return request(`/api/v1/links/${encodeURIComponent(code)}`)
}

export function getAnalytics(code, days = 7) {
  return request(`/api/v1/links/${encodeURIComponent(code)}/analytics?days=${days}`)
}
