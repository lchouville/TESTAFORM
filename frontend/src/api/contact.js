import { apiFetch } from './client'

/** POST /api/contact-messages : message à la Ligue depuis le formulaire de contact. */
export function sendContactMessage(message) {
  return apiFetch('/api/contact-messages', { method: 'POST', body: message })
}

/** GET /api/contact-messages : messages reçus, plus récents d'abord (admin Ligue). */
export function fetchContactMessages() {
  return apiFetch('/api/contact-messages')
}

/** PUT /api/contact-messages/{id} : marquer comme traité ('handled') ou rouvrir ('new'). */
export function setContactMessageStatus(id, status) {
  return apiFetch(`/api/contact-messages/${encodeURIComponent(id)}`, { method: 'PUT', body: { status } })
}

/** DELETE /api/contact-messages/{id} : suppression d'un message (admin Ligue). */
export function deleteContactMessage(id) {
  return apiFetch(`/api/contact-messages/${encodeURIComponent(id)}`, { method: 'DELETE' })
}
