import { apiFetch } from './client'

/** GET /api/sessions : sessions visibles par l'utilisateur, plus récentes d'abord. */
export function fetchSessions() {
  return apiFetch('/api/sessions')
}

/** GET /api/participants : participants des sessions visibles. */
export function fetchParticipants() {
  return apiFetch('/api/participants')
}
