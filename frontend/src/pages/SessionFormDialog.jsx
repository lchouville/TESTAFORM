import { useState } from 'react'
import { fetchTests } from '../api/tests'
import { createSession, fetchOrganizations, fetchSession, updateSession } from '../api/sessions'
import { useApi } from '../api/useApi'
import Alert from '../components/Alert'
import Dialog, { DialogActions, FieldRow } from '../components/Dialog'
import TextField, { SelectField, TextAreaField } from '../components/TextField'
import { SESSION_CATEGORY, SESSION_STATUS } from '../labels'

const CATEGORY_OPTIONS = Object.entries(SESSION_CATEGORY).map(([value, label]) => ({ value, label }))
const STATUS_OPTIONS = Object.entries(SESSION_STATUS).map(([value, s]) => ({ value, label: s.label }))

// Création d'une session, ou modification quand `sessionId` est fourni.
// L'admin Ligue choisit la structure ; celle d'un délégué est imposée.
export default function SessionFormDialog({ user, sessionId, onClose, onSaved }) {
  const chooseOrg = user.role === 'league_admin'
  const { data: organizations } = useApi(() => (chooseOrg ? fetchOrganizations() : Promise.resolve([])), [chooseOrg])
  const { data: session, error: loadError } = useApi(
    () => (sessionId ? fetchSession(sessionId) : Promise.resolve(null)),
    [sessionId],
  )
  const { data: catalog } = useApi(fetchTests, [])
  // Tests cochés : null tant que l'utilisateur n'a rien changé (on affiche alors ceux de la session).
  const [picked, setPicked] = useState(null)
  const [error, setError] = useState(null)
  const [loading, setLoading] = useState(false)

  const editing = Boolean(sessionId)

  async function handleSubmit(event) {
    event.preventDefault()
    const form = Object.fromEntries(new FormData(event.currentTarget))
    const body = { organization_id: '', ...form }
    if (picked) body.test_ids = [...picked]
    setError(null)
    setLoading(true)
    try {
      if (editing) await updateSession(sessionId, body)
      else await createSession(body)
      onSaved()
    } catch (err) {
      setError(err.message)
      setLoading(false)
    }
  }

  const title = editing ? 'Modifier la session' : 'Nouvelle session'
  if (editing && !session) {
    return (
      <Dialog title={title} onClose={onClose}>
        {loadError ? <Alert>Impossible de charger la session</Alert> : <p className="dialog__text">Chargement…</p>}
      </Dialog>
    )
  }

  const checked = picked ?? new Set(session?.test_ids ?? [])
  function toggle(id) {
    const next = new Set(checked)
    if (!next.delete(id)) next.add(id)
    setPicked(next)
  }
  // Catalogue groupé par qualité physique (déjà trié côté API).
  const byQuality = (catalog ?? []).reduce((acc, t) => {
    ;(acc[t.quality] ??= []).push(t)
    return acc
  }, {})

  return (
    <Dialog title={title} onClose={onClose}>
      <form onSubmit={handleSubmit}>
        {error && <Alert>{error}</Alert>}
        <TextField id="name" label="Nom de la session" maxLength={150} defaultValue={session?.name} required />
        {chooseOrg && (
          // key : le defaultValue d'un select n'est lu qu'au montage, on
          // attend donc les options avant de le monter.
          <SelectField
            key={organizations ? 'ready' : 'loading'}
            id="organization_id"
            label="Structure"
            options={(organizations ?? []).map((o) => ({ value: o.id, label: o.name }))}
            placeholder={organizations ? 'Choisir une structure' : 'Chargement…'}
            defaultValue={session?.organization_id ?? ''}
            required
          />
        )}
        <FieldRow>
          <TextField id="date" label="Date" type="date" defaultValue={session?.date} required />
          <TextField id="location" label="Lieu (facultatif)" maxLength={200} defaultValue={session?.location} />
        </FieldRow>
        <FieldRow>
          <SelectField
            id="category"
            label="Catégorie"
            options={CATEGORY_OPTIONS}
            placeholder="Choisir"
            defaultValue={session?.category ?? ''}
            required
          />
          <SelectField id="status" label="Statut" options={STATUS_OPTIONS} defaultValue={session?.status ?? 'draft'} required />
        </FieldRow>
        <fieldset className="field test-picker">
          <legend>Tests proposés ({checked.size} choisi{checked.size > 1 ? 's' : ''})</legend>
          {!catalog && <p className="field__hint">Chargement…</p>}
          {Object.entries(byQuality).map(([quality, list]) => {
            const count = list.filter((t) => checked.has(t.id)).length
            return (
              <details key={quality} className="test-picker__group" open={count > 0}>
                <summary>
                  <span>{quality}</span>
                  <span className="test-picker__count">{count}/{list.length}</span>
                </summary>
                <div className="test-picker__blocks">
                  {list.map((t) => (
                    <button
                      key={t.id}
                      type="button"
                      className="test-picker__block"
                      aria-pressed={checked.has(t.id)}
                      onClick={() => toggle(t.id)}
                    >
                      <span>{t.name}</span>
                      <span className="test-picker__state">{checked.has(t.id) ? 'Activé' : 'Désactivé'}</span>
                    </button>
                  ))}
                </div>
              </details>
            )
          })}
        </fieldset>
        <TextAreaField id="staff" label="Encadrants (facultatif)" defaultValue={session?.staff} />
        <DialogActions onCancel={onClose} submitLabel={editing ? 'Enregistrer' : 'Créer la session'} loading={loading} />
      </form>
    </Dialog>
  )
}
