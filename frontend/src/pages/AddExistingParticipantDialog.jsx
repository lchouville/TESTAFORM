import { useState } from 'react'
import { addSessionParticipant, fetchParticipants, fetchSessionParticipants } from '../api/sessions'
import { useApi } from '../api/useApi'
import Alert from '../components/Alert'
import Button from '../components/Button'
import Dialog from '../components/Dialog'
import { SearchBox } from '../components/ListToolbar'
import { matchesWords } from '../labels'
import './GroupMembersDialog.css'

// Inscrit à une session une personne déjà connue de sa structure.
export default function AddExistingParticipantDialog({ session, onClose, onAdded }) {
  const { data: all, error: loadError } = useApi(fetchParticipants)
  const { data: inSession } = useApi(() => fetchSessionParticipants(session.id), [session.id])
  const [query, setQuery] = useState('')
  const [error, setError] = useState(null)

  const title = 'Ajouter une personne existante'
  if (!all || !inSession) {
    return (
      <Dialog title={title} onClose={onClose}>
        {loadError ? <Alert>Impossible de charger les participants</Alert> : <p className="dialog__text">Chargement…</p>}
      </Dialog>
    )
  }

  const taken = new Set(inSession.map((p) => p.id))
  const candidates = all.filter(
    (p) => !taken.has(p.id) && p.organization_id === session.organization_id && matchesWords(query, p.first_name, p.last_name),
  )

  async function add(p) {
    setError(null)
    try {
      await addSessionParticipant(session.id, p.id)
      onAdded()
    } catch (err) {
      setError(err.message)
    }
  }

  return (
    <Dialog title={title} onClose={onClose}>
      {error && <Alert>{error}</Alert>}
      <SearchBox label="Rechercher une personne" value={query} onChange={setQuery} />
      <ul className="members__list members__list--scroll">
        {candidates.length === 0 && <li className="members__empty">Aucune personne à ajouter</li>}
        {candidates.map((p) => (
          <li key={p.id}>
            <span>{p.first_name} {p.last_name}{p.group && <span className="members__from"> · {p.group}</span>}</span>
            <Button variant="ghost" icon="plus" aria-label={`Ajouter ${p.first_name} ${p.last_name}`} onClick={() => add(p)} />
          </li>
        ))}
      </ul>
    </Dialog>
  )
}
