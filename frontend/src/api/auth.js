const API_URL = import.meta.env.VITE_API_URL

export class AuthError extends Error {}

/**
 * Calls POST /api/login on the backend.
 * Always sends application/json: the backend's CSRF defense (RequireJSON
 * middleware) rejects anything else, so this is not optional.
 */
export async function login(email, password) {
  const response = await fetch(`${API_URL}/api/login`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ email, password }),
  })

  const data = await response.json().catch(() => ({}))

  if (!response.ok) {
    throw new AuthError(data.error || 'Identifiants invalides')
  }

  return data
}
