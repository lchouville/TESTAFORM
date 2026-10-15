import { apiFetch } from './client'

/** GET /api/tests : catalogue des tests physiques. */
export function fetchTests() {
  return apiFetch('/api/tests')
}

/** GET /api/tests/{id} : fiche d'un test et ses barèmes. */
export function fetchTest(id) {
  return apiFetch(`/api/tests/${encodeURIComponent(id)}`)
}

/** POST /api/tests : ajout d'un test au catalogue (admin Ligue). */
export function createTest(test) {
  return apiFetch('/api/tests', { method: 'POST', body: test })
}

/** GET /api/qualities : qualités physiques proposées pour un nouveau test. */
export function fetchQualities() {
  return apiFetch('/api/qualities')
}

/** PUT /api/tests/{id} : modification de la fiche d'un test (admin Ligue). */
export function updateTest(id, test) {
  return apiFetch(`/api/tests/${encodeURIComponent(id)}`, { method: 'PUT', body: test })
}

/** DELETE /api/tests/{id} : suppression d'un test sans résultats (admin Ligue). */
export function deleteTest(id) {
  return apiFetch(`/api/tests/${encodeURIComponent(id)}`, { method: 'DELETE' })
}

/** GET /api/grid-options : niveaux et tranches d'âge proposés pour une règle de barème. */
export function fetchGridOptions() {
  return apiFetch('/api/grid-options')
}

/** POST /api/tests/{id}/grids : ajout d'une règle de barème (admin Ligue). */
export function createGrid(testId, grid) {
  return apiFetch(`/api/tests/${encodeURIComponent(testId)}/grids`, { method: 'POST', body: grid })
}

/** PUT /api/grids/{id} : modification d'une règle de barème (admin Ligue). */
export function updateGrid(id, grid) {
  return apiFetch(`/api/grids/${encodeURIComponent(id)}`, { method: 'PUT', body: grid })
}

/** DELETE /api/grids/{id} : suppression d'une règle de barème (admin Ligue). */
export function deleteGrid(id) {
  return apiFetch(`/api/grids/${encodeURIComponent(id)}`, { method: 'DELETE' })
}
