import { apiFetch } from './client'

/** GET /api/dashboard : chiffres et derniers utilisateurs (admin Ligue). */
export function fetchDashboard() {
  return apiFetch('/api/dashboard')
}

/** GET /api/progress : totaux publics, sans connexion. */
export function fetchProgress() {
  return apiFetch('/api/progress')
}
