import { useSyncExternalStore } from 'react'
import { dismissRejected, flush, getState, subscribe } from '../api/outbox'
import { sendQueuedResult } from '../api/sessions'
import Alert from './Alert'
import Button from './Button'

// Résultats saisis sans connexion (ou refusés au renvoi) : visibles sur toutes les pages.
export default function OutboxStatus() {
  const { queue, rejected } = useSyncExternalStore(subscribe, getState)
  if (queue.length === 0 && rejected.length === 0) return null
  return (
    <>
      {queue.length > 0 && (
        <Alert tone="warning">
          {queue.length} résultat{queue.length > 1 ? 's' : ''} en attente d’envoi : conservé{queue.length > 1 ? 's' : ''} sur cet appareil,
          envoi automatique dès que la connexion revient.{' '}
          <Button variant="secondary" onClick={() => flush(sendQueuedResult)}>
            Envoyer maintenant
          </Button>
        </Alert>
      )}
      {rejected.length > 0 && (
        <Alert>
          {rejected.length} résultat{rejected.length > 1 ? 's' : ''} refusé{rejected.length > 1 ? 's' : ''} au renvoi (
          {[...new Set(rejected.map((r) => r.message))].join(' ; ')}).{' '}
          <Button variant="secondary" onClick={dismissRejected}>
            Compris
          </Button>
        </Alert>
      )}
    </>
  )
}
