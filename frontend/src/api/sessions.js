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

/** POST /api/participants/{id}/access-token : nouveau lien d'accès { token, url } (l'ancien cesse de marcher). */
export function createAccessToken(id) {
  return apiFetch(`/api/participants/${encodeURIComponent(id)}/access-token`, { method: 'POST' })
}

/** GET /api/p/{token} : identité du participant, sans connexion. */
/** GET /api/p/{token}/history : résultats de la même personne dans le temps, par test. */
export function fetchParticipantHistory(token) {
  return apiFetch(`/api/p/${encodeURIComponent(token)}/history`)
}

export function fetchParticipantByToken(token) {
  return apiFetch(`/api/p/${encodeURIComponent(token)}`)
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

/** GET /api/groups : groupes des sessions visibles, avec leur session et leur effectif. */
export function fetchAllGroups() {
  return apiFetch('/api/groups')
}

/** GET /api/sessions/{id}/groups : groupes d'une session, avec leur effectif. */
export function fetchGroups(sessionId) {
  return apiFetch(`/api/sessions/${encodeURIComponent(sessionId)}/groups`)
}

/** POST /api/sessions/{id}/groups : création d'un groupe dans une session. */
export function createGroup(sessionId, name) {
  return apiFetch(`/api/sessions/${encodeURIComponent(sessionId)}/groups`, { method: 'POST', body: { name } })
}

/** PUT /api/groups/{id} : renommage d'un groupe. */
export function updateGroup(id, name) {
  return apiFetch(`/api/groups/${encodeURIComponent(id)}`, { method: 'PUT', body: { name } })
}

/** DELETE /api/groups/{id} : suppression d'un groupe (ses participants restent dans la session). */
export function deleteGroup(id) {
  return apiFetch(`/api/groups/${encodeURIComponent(id)}`, { method: 'DELETE' })
}

/**
 * POST /api/sessions/{id}/participants/import : importe les lignes d'un fichier.
 * dryRun = true renvoie l'aperçu sans rien enregistrer ; onDuplicate : 'skip' | 'update'.
 */
export function importParticipants(sessionId, rows, { dryRun, onDuplicate }) {
  return apiFetch(`/api/sessions/${encodeURIComponent(sessionId)}/participants/import`, {
    method: 'POST',
    body: { rows, dry_run: dryRun, on_duplicate: onDuplicate },
  })
}

/** GET /api/groups/{id}/members : participants de la session du groupe, avec leur appartenance. */
export function fetchGroupMembers(groupId) {
  return apiFetch(`/api/groups/${encodeURIComponent(groupId)}/members`)
}

/** PUT /api/groups/{id}/members : définit les membres du groupe (ids des participants). */
export function setGroupMembers(groupId, participantIds) {
  return apiFetch(`/api/groups/${encodeURIComponent(groupId)}/members`, {
    method: 'PUT',
    body: { participant_ids: participantIds },
  })
}

/** GET /api/sessions/{id}/entry : tests, participants et résultats d'une session. */
export function fetchEntrySheet(sessionId) {
  return apiFetch(`/api/sessions/${encodeURIComponent(sessionId)}/entry`)
}

/** PUT /api/sessions/{id}/results : enregistre (ou, avec null, retire) un résultat ; renvoie le niveau calculé. */
export function saveResult(sessionId, participantId, testId, performance) {
  return apiFetch(`/api/sessions/${encodeURIComponent(sessionId)}/results`, {
    method: 'PUT',
    body: { participant_id: participantId, test_id: testId, performance },
  })
}

/** GET /api/p/{token}/sheet : fiche de résultats d'un participant, sans connexion. */
export function fetchParticipantSheet(token) {
  return apiFetch(`/api/p/${encodeURIComponent(token)}/sheet`)
}
