// Vide par défaut : l'API est servie sur la même origine que le front
// (nginx en Docker, proxy Vite en dev), ce qui permet au cookie de session
// HttpOnly de circuler sans CORS.
const API_URL = import.meta.env.VITE_API_URL ?? ''

export class ApiError extends Error {
  constructor(message, status, fields) {
    super(message)
    this.status = status
    // Erreurs par champ ({ clé: message }) quand l'API les détaille.
    this.fields = fields ?? {}
  }
}

/**
 * Appel JSON vers l'API. Toujours en application/json : le backend
 * (middleware RequireJSON) refuse le reste, c'est sa défense CSRF.
 */
export async function apiFetch(path, { method = 'GET', body } = {}) {
  // Build démo (GitHub Pages) : faux backend en lecture seule, retiré des autres builds.
  if (import.meta.env.VITE_DEMO) return (await import('../demo/demoApi')).demoFetch(path, { method, body })
  const response = await fetch(`${API_URL}${path}`, {
    method,
    credentials: 'same-origin',
    headers: body !== undefined || method !== 'GET' ? { 'Content-Type': 'application/json' } : undefined,
    body: body !== undefined ? JSON.stringify(body) : undefined,
  })

  if (response.status === 204) return null

  const data = await response.json().catch(() => ({}))
  if (!response.ok) {
    throw new ApiError(data.error || 'Erreur inattendue', response.status, data.fields)
  }
  return data
}
