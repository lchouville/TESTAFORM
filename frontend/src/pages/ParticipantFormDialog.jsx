import { useState } from 'react'
import { createParticipant, fetchGroups, fetchOrganizations, fetchParticipant, fetchSessions, updateParticipant } from '../api/sessions'
import { useApi } from '../api/useApi'
import Alert from '../components/Alert'
import Dialog, { DialogActions, FieldRow } from '../components/Dialog'
import TextField, { SelectField } from '../components/TextField'
import { formatDate, SEX } from '../labels'

const SEX_OPTIONS = Object.entries(SEX).map(([value, label]) => ({ value, label }))

// Âge minimum de la batterie de tests (première tranche d'âge : 6-10 ans).
const MIN_AGE = 6

// Âge en années révolues à la date `on` (dates 'AAAA-MM-JJ'), comme le
// calcule l'API (TIMESTAMPDIFF).
function ageAt(birth, on) {
  const [by, bm, bd] = birth.split('-').map(Number)
  const [y, m, d] = on.split('-').map(Number)
  return y - by - (m < bm || (m === bm && d < bd) ? 1 : 0)
}

function today() {
  const now = new Date()
  return `${now.getFullYear()}-${String(now.getMonth() + 1).padStart(2, '0')}-${String(now.getDate()).padStart(2, '0')}`
}

// Saisie manuelle d'une personne dans une structure (et, si on en choisit une,
// dans une session non terminée), ou modification quand `participantId` est
// fourni. presetSessionId : session choisie d'avance (page d'une session).
export default function ParticipantFormDialog({ participantId, presetSessionId, onClose, onSaved }) {
  const { data: sessions } = useApi(fetchSessions)
  const { data: orgs } = useApi(fetchOrganizations)
  const { data: participant, error: loadError } = useApi(
    () => (participantId ? fetchParticipant(participantId) : Promise.resolve(null)),
    [participantId],
  )
  const [error, setError] = useState(null)
  const [loading, setLoading] = useState(false)
  // Suivis pour l'avertissement d'âge (les champs restent non contrôlés).
  const [sessionId, setSessionId] = useState(presetSessionId ?? null)
  const [birthDate, setBirthDate] = useState(null)
  const [orgChoice, setOrgChoice] = useState('')
  const editing = Boolean(participantId)

  // Structure de la personne : celle de la session choisie, sinon le choix
  // (un délégué n'en a qu'une).
  const chosenSession = sessions?.find((s) => s.id === sessionId)
  const orgId =
    participant?.organization_id ||
    orgs?.find((o) => o.name === chosenSession?.organization)?.id ||
    (orgs?.length === 1 ? orgs[0].id : orgChoice)
  const pickOrg = !editing && !sessionId && (orgs?.length ?? 0) > 1

  // Groupes de la structure (facultatif) ; le select est remonté quand la
  // structure change, ce qui remet le groupe à « Aucun ».
  const { data: groups } = useApi(fetchGroups)
  const groupOptions = [
    { value: '', label: 'Aucun groupe' },
    ...(groups ?? []).filter((g) => g.organization_id === orgId).map((g) => ({ value: g.id, label: g.name })),
  ]

  const sessionOptions = (sessions ?? [])
    .filter((s) => s.status !== 'closed')
    .map((s) => ({ value: s.id, label: `${s.name} — ${formatDate(s.date)}` }))

  // Âge à la date de la session choisie, à défaut aujourd'hui.
  const birth = birthDate ?? participant?.birth_date ?? ''
  const sessionDate = chosenSession?.date ?? today()
  const age = /^\d{4}-\d{2}-\d{2}$/.test(birth) ? ageAt(birth, sessionDate) : null

  async function handleSubmit(event) {
    event.preventDefault()
    const form = Object.fromEntries(new FormData(event.currentTarget))
    const body = {
      session_id: form.session_id ?? '',
      organization_id: orgId,
      first_name: form.first_name,
      last_name: form.last_name,
      birth_date: form.birth_date,
      sex: form.sex,
      height_cm: Number(form.height_cm),
      weight_kg: Number(form.weight_kg),
      email: form.email,
      group_id: form.group_id ?? '',
    }
    setError(null)
    setLoading(true)
    try {
      if (editing) await updateParticipant(participantId, body)
      else await createParticipant(body)
      onSaved()
    } catch (err) {
      setError(err.message)
      setLoading(false)
    }
  }

  const title = editing ? 'Modifier le participant' : 'Nouveau participant'
  if (editing && !participant) {
    return (
      <Dialog title={title} onClose={onClose}>
        {loadError ? <Alert>Impossible de charger le participant</Alert> : <p className="dialog__text">Chargement…</p>}
      </Dialog>
    )
  }

  return (
    <Dialog title={title} onClose={onClose}>
      <form onSubmit={handleSubmit}>
        {error && <Alert>{error}</Alert>}
        {!editing && (
          // key : le defaultValue d'un select n'est lu qu'au montage, on
          // attend donc les options avant de le monter.
          <SelectField
            key={sessions ? 'ready' : 'loading'}
            id="session_id"
            label="Inscrire à une session (facultatif)"
            options={sessionOptions}
            placeholder={sessions ? 'Aucune session' : 'Chargement…'}
            defaultValue={presetSessionId ?? ''}
            onChange={(e) => setSessionId(e.target.value)}
          />
        )}
        {pickOrg && (
          <SelectField
            id="organization_id"
            label="Structure"
            options={orgs.map((o) => ({ value: o.id, label: o.name }))}
            placeholder="Choisir une structure"
            onChange={(e) => setOrgChoice(e.target.value)}
            required
          />
        )}
        <SelectField
          key={`${orgId}-${groups ? 'ready' : 'loading'}`}
          id="group_id"
          label="Groupe (facultatif)"
          options={groupOptions}
          defaultValue={participant?.group_id ?? ''}
          disabled={!orgId}
        />
        <FieldRow>
          <TextField id="first_name" label="Prénom" maxLength={100} defaultValue={participant?.first_name} required />
          <TextField id="last_name" label="Nom" maxLength={100} defaultValue={participant?.last_name} required />
        </FieldRow>
        <FieldRow>
          <TextField
            id="birth_date"
            label="Date de naissance"
            type="date"
            defaultValue={participant?.birth_date}
            onChange={(e) => setBirthDate(e.target.value)}
            required
          />
          <SelectField
            id="sex"
            label="Sexe"
            options={SEX_OPTIONS}
            placeholder="Choisir"
            defaultValue={participant?.sex ?? ''}
            required
          />
        </FieldRow>
        {age !== null && age < MIN_AGE && (
          <Alert tone="warning">
            {age < 0
              ? 'La date de naissance est postérieure à la date de la session.'
              : `Ce participant aura ${age} an${age > 1 ? 's' : ''} le jour de la session : l’âge minimum des tests est de ${MIN_AGE} ans.`}{' '}
            Vous pouvez tout de même l’enregistrer.
          </Alert>
        )}
        <FieldRow>
          <TextField
            id="height_cm"
            label="Taille (cm)"
            type="number"
            min={50}
            max={250}
            step={0.1}
            defaultValue={participant?.height_cm}
            required
          />
          <TextField
            id="weight_kg"
            label="Poids (kg)"
            type="number"
            min={10}
            max={300}
            step={0.1}
            defaultValue={participant?.weight_kg}
            required
          />
        </FieldRow>
        <TextField
          id="email"
          label="E-mail (facultatif)"
          icon="mail"
          type="email"
          maxLength={150}
          defaultValue={participant?.email}
        />
        <DialogActions
          onCancel={onClose}
          submitLabel={editing ? 'Enregistrer' : 'Ajouter le participant'}
          loading={loading}
        />
      </form>
    </Dialog>
  )
}
