const API_BASE =
  typeof window !== 'undefined' && typeof window.MATRIX_API_BASE === 'string'
    ? window.MATRIX_API_BASE
    : ''

async function parseJson(res) {
  const data = await res.json().catch(() => ({}))
  if (!res.ok) {
    throw new Error(data.error || data.details || `request failed (${res.status})`)
  }
  return data
}

export async function issueToken(username, password) {
  const res = await fetch(`${API_BASE}/api/v1/auth/token`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ username, password }),
  })
  return parseJson(res)
}

export async function runQrPipeline(token, matrix) {
  const res = await fetch(`${API_BASE}/api/v1/matrix/qr`, {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json',
      Authorization: `Bearer ${token}`,
    },
    body: JSON.stringify({ matrix }),
  })
  return parseJson(res)
}
