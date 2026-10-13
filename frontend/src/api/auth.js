import { apiFetch, ApiError } from './client'

/** POST /api/login : ouvre la session (cookie HttpOnly posé par le backend). */
export async function login(email, password) {
  try {
    return await apiFetch('/api/login', { method: 'POST', body: { email, password } })
  } catch (err) {
    if (err instanceof ApiError && (err.status === 400 || err.status === 401)) {
      throw new ApiError('Identifiants invalides', err.status)
    }
    throw err
  }
}

/** GET /api/me : utilisateur de la session en cours, ou null s'il n'y en a pas. */
export async function currentUser() {
  try {
    return await apiFetch('/api/me')
  } catch (err) {
    if (err instanceof ApiError && err.status === 401) return null
    throw err
  }
}

/** POST /api/logout : révoque la session côté serveur. */
export function logout() {
  return apiFetch('/api/logout', { method: 'POST' })
}
