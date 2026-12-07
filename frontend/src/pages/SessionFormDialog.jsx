import { useState } from 'react'
import { fetchTests } from '../api/tests'
import { createSession, fetchGroups, fetchOrganizations, fetchSession, fetchSessionGroups, setSessionGroups, updateSession } from '../api/sessions'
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
  const { data: allGroups } = useApi(fetchGroups, [])
  const { data: assigned } = useApi(() => (sessionId ? fetchSessionGroups(sessionId) : Promise.resolve([])), [sessionId])
  const [pickedGroups, setPickedGroups] = useState(null) // idem pour les groupes
  const [category, setCategory] = useState(null) // null = celle de la session
  const [orgId, setOrgId] = useState('')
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
      const saved = editing ? await updateSession(sessionId, body) : await createSession(body)
      // Les groupes ne concernent que les sessions de groupe ; sans changement, on ne touche à rien.
      if ((category ?? session?.category) === 'group' && pickedGroups) await setSessionGroups(sessionId ?? saved.id, [...chosenGroups])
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
  const currentCategory = category ?? session?.category
  const org = chooseOrg ? orgId || session?.organization_id : null
  // Seuls les groupes de la structure de la session sont proposables.
  const groupOptions = (allGroups ?? []).filter((g) => !org || g.organization_id === org)
  // Changer de structure désélectionne les groupes de l'ancienne.
  const chosenGroups = new Set(
    (pickedGroups ? [...pickedGroups] : (assigned ?? []).map((g) => g.id)).filter((id) => groupOptions.some((g) => g.id === id)),
  )
  function toggleGroup(id) {
    const next = new Set(chosenGroups)
    if (!next.delete(id)) next.add(id)
    setPickedGroups(next)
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
            onChange={(e) => setOrgId(e.target.value)}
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
            onChange={(e) => setCategory(e.target.value)}
            required
          />
          <SelectField id="status" label="Statut" options={STATUS_OPTIONS} defaultValue={session?.status ?? 'draft'} required />
        </FieldRow>
        {currentCategory === 'group' && (
          <fieldset className="field">
            <legend>Groupes de la session ({chosenGroups.size} choisi{chosenGroups.size > 1 ? 's' : ''})</legend>
            {!allGroups && <p className="field__hint">Chargement…</p>}
            {allGroups && groupOptions.length === 0 && (
              <p className="field__hint">Aucun groupe{chooseOrg && !org ? ' : choisissez d’abord une structure' : ' dans cette structure : créez-en depuis la page Groupes'}</p>
            )}
            {groupOptions.map((g) => (
              <label key={g.id} style={{ display: "block" }}>
                <input type="checkbox" checked={chosenGroups.has(g.id)} onChange={() => toggleGroup(g.id)} /> {g.name}
                <span className="field__hint"> · {g.participants} participant{g.participants > 1 ? 's' : ''}</span>
              </label>
            ))}
          </fieldset>
        )}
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
