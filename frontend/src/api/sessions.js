import { apiFetch } from './client'

/** GET /api/sessions : sessions visibles par l'utilisateur, plus récentes d'abord. */
export function fetchSessions() {
  return apiFetch('/api/sessions')
}

/** GET /api/participants : participants des sessions visibles. */
export function fetchParticipants() {
  return apiFetch('/api/participants')
}

/** POST /api/participants : saisie manuelle d'un participant dans une session. */
export function createParticipant(participant) {
  return apiFetch('/api/participants', { method: 'POST', body: participant })
}

/** GET /api/participants/{id} : champs modifiables d'un participant. */
export function fetchParticipant(id) {
  return apiFetch(`/api/participants/${encodeURIComponent(id)}`)
}

/** PUT /api/participants/{id} : modification d'un participant. */
export function updateParticipant(id, participant) {
  return apiFetch(`/api/participants/${encodeURIComponent(id)}`, { method: 'PUT', body: participant })
}

/** DELETE /api/participants/{id} : suppression d'un participant et de ses résultats. */
export function deleteParticipant(id) {
  return apiFetch(`/api/participants/${encodeURIComponent(id)}`, { method: 'DELETE' })
}

/** GET /api/sessions/{id} : champs modifiables d'une session. */
export function fetchSession(id) {
  return apiFetch(`/api/sessions/${encodeURIComponent(id)}`)
}

/** POST /api/sessions : création d'une session. */
export function createSession(session) {
  return apiFetch('/api/sessions', { method: 'POST', body: session })
}

/** PUT /api/sessions/{id} : modification d'une session. */
export function updateSession(id, session) {
  return apiFetch(`/api/sessions/${encodeURIComponent(id)}`, { method: 'PUT', body: session })
}

/** DELETE /api/sessions/{id} : suppression d'une session sans résultats. */
export function deleteSession(id) {
  return apiFetch(`/api/sessions/${encodeURIComponent(id)}`, { method: 'DELETE' })
}

/** GET /api/organizations : structures proposées pour une session (admin Ligue). */
export function fetchOrganizations() {
  return apiFetch('/api/organizations')
}
