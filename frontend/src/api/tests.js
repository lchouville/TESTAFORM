import { apiFetch } from './client'

/** GET /api/tests : catalogue des tests physiques. */
export function fetchTests() {
  return apiFetch('/api/tests')
}

/** GET /api/tests/{id} : fiche d'un test et ses barèmes. */
export function fetchTest(id) {
  return apiFetch(`/api/tests/${encodeURIComponent(id)}`)
}
