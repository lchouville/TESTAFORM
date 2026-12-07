import { useState } from 'react'
import { createGroup, fetchSessions, updateGroup } from '../api/sessions'
import { useApi } from '../api/useApi'
import Alert from '../components/Alert'
import Dialog, { DialogActions } from '../components/Dialog'
import TextField, { SelectField } from '../components/TextField'
import { formatDate } from '../labels'

// Création d'un groupe (classe, équipe…) dans une session non terminée, ou
// renommage quand `group` est fourni (sa session ne change pas).
// presetSessionId : session choisie d'avance (création depuis la page d'une session).
export default function GroupFormDialog({ group, presetSessionId, onClose, onSaved }) {
  const { data: sessions } = useApi(fetchSessions)
  const [error, setError] = useState(null)
  const [loading, setLoading] = useState(false)
  const editing = Boolean(group)

  const sessionOptions = (sessions ?? [])
    .filter((s) => s.status !== 'closed')
    .map((s) => ({ value: s.id, label: `${s.name} — ${formatDate(s.date)}` }))

  async function handleSubmit(event) {
    event.preventDefault()
    const form = Object.fromEntries(new FormData(event.currentTarget))
    setError(null)
    setLoading(true)
    try {
      if (editing) await updateGroup(group.id, form.name)
      else await createGroup(form.session_id, form.name)
      onSaved()
    } catch (err) {
      setError(err.message)
      setLoading(false)
    }
  }

  return (
    <Dialog title={editing ? 'Renommer le groupe' : 'Nouveau groupe'} onClose={onClose}>
      <form onSubmit={handleSubmit}>
        {error && <Alert>{error}</Alert>}
        {!editing && (
          // key : le defaultValue d'un select n'est lu qu'au montage, on
          // attend donc les options avant de le monter.
          <SelectField
            key={sessions ? 'ready' : 'loading'}
            id="session_id"
            label="Session"
            options={sessionOptions}
            placeholder={sessions ? 'Choisir une session' : 'Chargement…'}
            defaultValue={presetSessionId ?? ''}
            required
          />
        )}
        <TextField
          id="name"
          label="Nom du groupe"
          hint="Une classe, une équipe…"
          maxLength={100}
          defaultValue={group?.name}
          required
        />
        <DialogActions onCancel={onClose} submitLabel={editing ? 'Enregistrer' : 'Créer le groupe'} loading={loading} />
      </form>
    </Dialog>
  )
}
