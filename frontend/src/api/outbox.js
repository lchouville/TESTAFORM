// Tampon local des saisies de résultats : une saisie qui n'a pas pu partir
// (réseau coupé, serveur indisponible) reste dans localStorage et est
// renvoyée toute seule. Seules des données de performance y sont gardées
// (ids de participant, de test et de session), jamais de nom.
import { ApiError } from './client'

const KEY = 'testaform-outbox'
const empty = () => ({ queue: [], rejected: [] })

function load() {
  try {
    return JSON.parse(localStorage.getItem(KEY)) ?? empty()
  } catch {
    return empty()
  }
}

let state = load()
let flushing = false
const listeners = new Set()

function commit(next, event) {
  state = next
  localStorage.setItem(KEY, JSON.stringify(state))
  listeners.forEach((l) => l(event))
}

export const cellKey = ({ sessionId, participantId, testId }) => `${sessionId}|${participantId}|${testId}`

/** Erreur à retenter plus tard : réseau, serveur, session expirée, trop de requêtes. */
export function isRetryable(err) {
  return !(err instanceof ApiError) || err.status >= 500 || [401, 408, 429].includes(err.status)
}

/** Met une saisie en file ; une seule entrée par cellule, la dernière valeur gagne. */
export function enqueue(entry) {
  const key = cellKey(entry)
  commit({ ...state, queue: [...state.queue.filter((q) => cellKey(q) !== key), entry] }, { type: 'queued', key })
}

/** Retire une entrée (la saisie a finalement pu partir directement). */
export function dequeue(key) {
  if (queued(key)) commit({ ...state, queue: state.queue.filter((q) => cellKey(q) !== key) }, { type: 'dequeued', key })
}

export const queued = (key) => state.queue.find((q) => cellKey(q) === key)

// Instantané stable (même objet tant que rien ne change) pour useSyncExternalStore.
export const getState = () => state

/** Écoute les changements et les événements { type: 'queued' | 'sent' | 'rejected', key, result?, message? }. */
export function subscribe(listener) {
  listeners.add(listener)
  return () => listeners.delete(listener)
}

/** Envoie la file dans l'ordre avec send(entry) ; s'arrête à la première erreur à retenter. */
export async function flush(send) {
  if (flushing) return
  flushing = true
  try {
    for (const entry of [...state.queue]) {
      const key = cellKey(entry)
      const rest = (s) => s.queue.filter((q) => cellKey(q) !== key)
      try {
        const result = await send(entry)
        commit({ ...state, queue: rest(state) }, { type: 'sent', key, result })
      } catch (err) {
        if (isRetryable(err)) return
        commit(
          { queue: rest(state), rejected: [...state.rejected, { ...entry, message: err.message }] },
          { type: 'rejected', key, message: err.message },
        )
      }
    }
  } finally {
    flushing = false
  }
}

export function dismissRejected() {
  commit({ ...state, rejected: [] }, { type: 'dismissed' })
}

/** Renvoie au retour du réseau et régulièrement tant que la file n'est pas vide. */
export function startAutoFlush(send, intervalMs = 30000) {
  const run = () => state.queue.length > 0 && flush(send)
  window.addEventListener('online', run)
  const timer = setInterval(run, intervalMs)
  run()
  return () => {
    window.removeEventListener('online', run)
    clearInterval(timer)
  }
}

/** Vide la file et les refus (tests, et réinitialisation de la démo). */
export function resetOutbox() {
  localStorage.removeItem(KEY)
  state = load()
  listeners.forEach((l) => l({ type: 'reset' }))
}
