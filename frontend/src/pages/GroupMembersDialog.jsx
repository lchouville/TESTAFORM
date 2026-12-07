import { useState } from 'react'
import { fetchGroupMembers, setGroupMembers } from '../api/sessions'
import { useApi } from '../api/useApi'
import Alert from '../components/Alert'
import Button from '../components/Button'
import Dialog, { DialogActions } from '../components/Dialog'
import { SearchBox } from '../components/ListToolbar'
import { matchesWords } from '../labels'
import './GroupMembersDialog.css'

// Membres d'un groupe : retirer les membres actuels, ajouter des participants
// de la même structure (un participant n'a qu'un groupe : l'ajouter ici le
// déplace depuis son groupe actuel). Les nouveaux membres rejoignent les
// sessions non terminées du groupe.
export default function GroupMembersDialog({ group, onClose, onSaved }) {
  const { data, error: loadError } = useApi(() => fetchGroupMembers(group.id), [group.id])
  const [picked, setPicked] = useState(null) // Set des ids membres ; null = inchangé
  const [query, setQuery] = useState('')
  const [error, setError] = useState(null)
  const [loading, setLoading] = useState(false)

  const title = `Membres — ${group.name}`
  if (!data) {
    return (
      <Dialog title={title} onClose={onClose}>
        {loadError ? <Alert>Impossible de charger les participants</Alert> : <p className="dialog__text">Chargement…</p>}
      </Dialog>
    )
  }

  const members = picked ?? new Set(data.filter((p) => p.member).map((p) => p.id))
  const change = (id, add) => {
    const next = new Set(members)
    if (add) next.add(id)
    else next.delete(id)
    setPicked(next)
  }
  const matches = (p) => matchesWords(query, p.first_name, p.last_name)
  const current = data.filter((p) => members.has(p.id))
  const others = data.filter((p) => !members.has(p.id) && matches(p))

  async function handleSubmit(event) {
    event.preventDefault()
    setError(null)
    setLoading(true)
    try {
      await setGroupMembers(group.id, [...members])
      onSaved()
    } catch (err) {
      setError(err.message)
      setLoading(false)
    }
  }

  return (
    <Dialog title={title} onClose={onClose}>
      <form onSubmit={handleSubmit}>
        {error && <Alert>{error}</Alert>}
        <h3 className="members__title">Dans le groupe ({current.length})</h3>
        <ul className="members__list">
          {current.length === 0 && <li className="members__empty">Aucun membre pour l'instant</li>}
          {current.map((p) => (
            <li key={p.id}>
              <span>{p.first_name} {p.last_name}</span>
              <Button variant="ghost" icon="close" aria-label={`Retirer ${p.first_name} ${p.last_name}`} onClick={() => change(p.id, false)} />
            </li>
          ))}
        </ul>

        <h3 className="members__title">Ajouter des participants de la structure</h3>
        <SearchBox label="Rechercher un participant" value={query} onChange={setQuery} />
        <ul className="members__list members__list--scroll">
          {others.length === 0 && (
            <li className="members__empty">{data.length === 0 ? 'Aucun participant dans cette structure' : 'Aucun participant à ajouter'}</li>
          )}
          {others.map((p) => (
            <li key={p.id}>
              <span>
                {p.first_name} {p.last_name}
                {p.group && <span className="members__from"> · actuellement dans {p.group}</span>}
              </span>
              <Button variant="ghost" icon="plus" aria-label={`Ajouter ${p.first_name} ${p.last_name}`} onClick={() => change(p.id, true)} />
            </li>
          ))}
        </ul>
        <DialogActions onCancel={onClose} submitLabel="Enregistrer" loading={loading} />
      </form>
    </Dialog>
  )
}
