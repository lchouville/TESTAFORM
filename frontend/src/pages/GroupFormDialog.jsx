import { useState } from 'react'
import { createGroup, fetchOrganizations, updateGroup } from '../api/sessions'
import { useApi } from '../api/useApi'
import Alert from '../components/Alert'
import Dialog, { DialogActions } from '../components/Dialog'
import TextField, { SelectField } from '../components/TextField'

// Création d'un groupe (classe, équipe…) dans une structure, ou renommage
// quand `group` est fourni. Un délégué crée toujours dans sa structure : le
// choix n'apparaît que s'il y en a plusieurs.
export default function GroupFormDialog({ group, onClose, onSaved }) {
  const editing = Boolean(group)
  const { data: orgs } = useApi(() => (editing ? Promise.resolve([]) : fetchOrganizations()))
  const [error, setError] = useState(null)
  const [loading, setLoading] = useState(false)
  const pickOrg = !editing && (orgs?.length ?? 0) > 1

  async function handleSubmit(event) {
    event.preventDefault()
    const form = Object.fromEntries(new FormData(event.currentTarget))
    setError(null)
    setLoading(true)
    try {
      if (editing) await updateGroup(group.id, form.name)
      else await createGroup({ name: form.name, organization_id: form.organization_id ?? orgs?.[0]?.id ?? '' })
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
        {pickOrg && (
          <SelectField
            id="organization_id"
            label="Structure"
            options={orgs.map((o) => ({ value: o.id, label: o.name }))}
            placeholder="Choisir une structure"
            required
          />
        )}
        <TextField
          id="name"
          label="Nom du groupe"
          hint="Une classe, une équipe… réutilisable dans plusieurs sessions"
          maxLength={100}
          defaultValue={group?.name}
          required
        />
        <DialogActions onCancel={onClose} submitLabel={editing ? 'Enregistrer' : 'Créer le groupe'} loading={loading} />
      </form>
    </Dialog>
  )
}
