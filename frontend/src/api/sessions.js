import { apiFetch } from './client'

/** GET /api/sessions : sessions visibles par l'utilisateur, plus récentes d'abord. */
export function fetchSessions() {
  return apiFetch('/api/sessions')
}

/** GET /api/participants : une ligne par personne des structures visibles. */
export function fetchParticipants() {
  return apiFetch('/api/participants')
}

/** POST /api/participants : saisie manuelle d'une personne dans une structure (et, si session_id, dans cette session). */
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

/** GET /api/groups : groupes des structures visibles, avec leur effectif et leur nombre de sessions. */
export function fetchGroups() {
  return apiFetch('/api/groups')
}

/** GET /api/sessions/{id}/groups : groupes affectés à une session. */
export function fetchSessionGroups(sessionId) {
  return apiFetch(`/api/sessions/${encodeURIComponent(sessionId)}/groups`)
}

/** PUT /api/sessions/{id}/groups : définit les groupes affectés (leurs membres rejoignent la session). */
export function setSessionGroups(sessionId, groupIds) {
  return apiFetch(`/api/sessions/${encodeURIComponent(sessionId)}/groups`, { method: 'PUT', body: { group_ids: groupIds } })
}

/** GET /api/sessions/{id}/participants : participants d'une session (seuls ou via un groupe). */
export function fetchSessionParticipants(sessionId) {
  return apiFetch(`/api/sessions/${encodeURIComponent(sessionId)}/participants`)
}

/** POST /api/sessions/{id}/participants : inscrit une personne existante à la session. */
export function addSessionParticipant(sessionId, participantId) {
  return apiFetch(`/api/sessions/${encodeURIComponent(sessionId)}/participants`, { method: 'POST', body: { participant_id: participantId } })
}

/** DELETE /api/sessions/{id}/participants/{pid} : retire la personne de la session (elle reste dans la structure). */
export function removeSessionParticipant(sessionId, participantId) {
  return apiFetch(`/api/sessions/${encodeURIComponent(sessionId)}/participants/${encodeURIComponent(participantId)}`, { method: 'DELETE' })
}

/** POST /api/groups : création d'un groupe dans une structure ({ name, organization_id }). */
export function createGroup(group) {
  return apiFetch('/api/groups', { method: 'POST', body: group })
}

/** PUT /api/groups/{id} : renommage d'un groupe. */
export function updateGroup(id, name) {
  return apiFetch(`/api/groups/${encodeURIComponent(id)}`, { method: 'PUT', body: { name } })
}

/** DELETE /api/groups/{id} : suppression d'un groupe (ses participants restent dans leurs sessions). */
export function deleteGroup(id) {
  return apiFetch(`/api/groups/${encodeURIComponent(id)}`, { method: 'DELETE' })
}

/**
 * POST /api/sessions/{id}/participants/import : importe les lignes d'un fichier.
 * dryRun = true renvoie l'aperçu sans rien enregistrer ; onDuplicate : 'skip' | 'update'.
 */
export function importParticipants(sessionId, rows, { dryRun, onDuplicate, organizationId }) {
  // Sans session : la personne est ajoutée à sa structure seulement.
  const path = sessionId ? `/api/sessions/${encodeURIComponent(sessionId)}/participants/import` : '/api/participants/import'
  return apiFetch(path, {
    method: 'POST',
    body: { rows, dry_run: dryRun, on_duplicate: onDuplicate, organization_id: organizationId },
  })
}

/** Import de sessions, tests ou barèmes (voir importKinds.js) : même aperçu / confirmation que les participants. */
export function importRows(path, rows, { dryRun, onDuplicate }) {
  return apiFetch(path, { method: 'POST', body: { rows, dry_run: dryRun, on_duplicate: onDuplicate } })
}

/** GET /api/groups/{id}/members : participants de la structure du groupe, avec leur appartenance. */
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

/** Envoi d'une entrée du tampon local (voir outbox.js). */
export function sendQueuedResult({ sessionId, participantId, testId, performance }) {
  return saveResult(sessionId, participantId, testId, performance)
}

/** GET /api/p/{token}/sheet : fiche de résultats d'un participant, sans connexion. */
export function fetchParticipantSheet(token) {
  return apiFetch(`/api/p/${encodeURIComponent(token)}/sheet`)
}

// Exports : fichiers servis par l'API (liens de téléchargement, même origine).
// Indisponibles dans la démo (pas de backend).
export const EXPORTS_AVAILABLE = !import.meta.env.VITE_DEMO
export const listExportUrl = (kind, ext) => `/api/${kind}/export.${ext}` // participants | sessions | tests | grids
export const sessionExportUrl = (sessionId, ext) => `/api/sessions/${encodeURIComponent(sessionId)}/export.${ext}`
export const participantPdfUrl = (participantId) => `/api/participants/${encodeURIComponent(participantId)}/sheet.pdf`
export const publicPdfUrl = (token) => `/api/p/${encodeURIComponent(token)}/sheet.pdf`
