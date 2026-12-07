import { useState } from 'react'
import { fetchGroups, fetchSessionGroups, setSessionGroups } from '../api/sessions'
import { useApi } from '../api/useApi'
import Alert from '../components/Alert'
import Dialog, { DialogActions } from '../components/Dialog'
import './GroupMembersDialog.css'

// Groupes affectés à une session : cocher ceux dont les membres participent.
// Décocher un groupe en retire les membres sans résultat dans la session.
export default function SessionGroupsDialog({ session, onClose, onSaved }) {
  const { data: groups, error: loadError } = useApi(fetchGroups)
  const { data: assigned } = useApi(() => fetchSessionGroups(session.id), [session.id])
  const [picked, setPicked] = useState(null) // Set d'ids ; null = inchangé
  const [error, setError] = useState(null)
  const [loading, setLoading] = useState(false)

  const title = 'Groupes de la session'
  if (!groups || !assigned) {
    return (
      <Dialog title={title} onClose={onClose}>
        {loadError ? <Alert>Impossible de charger les groupes</Alert> : <p className="dialog__text">Chargement…</p>}
      </Dialog>
    )
  }

  const chosen = picked ?? new Set(assigned.map((g) => g.id))
  const toggle = (id) => {
    const next = new Set(chosen)
    if (!next.delete(id)) next.add(id)
    setPicked(next)
  }
  // Seuls les groupes de la structure de la session sont proposables.
  const options = groups.filter((g) => g.organization_id === session.organization_id)

  async function handleSubmit(event) {
    event.preventDefault()
    setError(null)
    setLoading(true)
    try {
      await setSessionGroups(session.id, [...chosen])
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
        <ul className="members__list members__list--scroll">
          {options.length === 0 && <li className="members__empty">Aucun groupe dans cette structure : créez-en depuis la page Groupes</li>}
          {options.map((g) => (
            <li key={g.id}>
              <label>
                <input type="checkbox" checked={chosen.has(g.id)} onChange={() => toggle(g.id)} /> {g.name}
                <span className="members__from"> · {g.participants} participant{g.participants > 1 ? 's' : ''}</span>
              </label>
            </li>
          ))}
        </ul>
        <DialogActions onCancel={onClose} submitLabel="Enregistrer" loading={loading} />
      </form>
    </Dialog>
  )
}
