import { apiFetch } from './client'

/** GET /api/dashboard : chiffres et derniers utilisateurs (admin Ligue). */
export function fetchDashboard() {
  return apiFetch('/api/dashboard')
}
