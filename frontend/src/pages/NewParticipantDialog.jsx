import { useState } from 'react'
import { createParticipant, fetchSessions } from '../api/sessions'
import { useApi } from '../api/useApi'
import Alert from '../components/Alert'
import Dialog, { DialogActions, FieldRow } from '../components/Dialog'
import TextField, { SelectField } from '../components/TextField'
import { formatDate, SEX } from '../labels'

const SEX_OPTIONS = Object.entries(SEX).map(([value, label]) => ({ value, label }))

// Saisie manuelle d'un participant dans une session non terminée.
export default function NewParticipantDialog({ onClose, onCreated }) {
  const { data: sessions } = useApi(fetchSessions)
  const [error, setError] = useState(null)
  const [loading, setLoading] = useState(false)

  const sessionOptions = (sessions ?? [])
    .filter((s) => s.status !== 'closed')
    .map((s) => ({ value: s.id, label: `${s.name} — ${formatDate(s.date)}` }))

  async function handleSubmit(event) {
    event.preventDefault()
    const form = Object.fromEntries(new FormData(event.currentTarget))
    setError(null)
    setLoading(true)
    try {
      await createParticipant({
        session_id: form.session_id,
        first_name: form.first_name,
        last_name: form.last_name,
        birth_date: form.birth_date,
        sex: form.sex,
        height_cm: Number(form.height_cm),
        weight_kg: Number(form.weight_kg),
        email: form.email,
      })
      onCreated()
    } catch (err) {
      setError(err.message)
      setLoading(false)
    }
  }

  return (
    <Dialog title="Nouveau participant" onClose={onClose}>
      <form onSubmit={handleSubmit}>
        {error && <Alert>{error}</Alert>}
        <SelectField
          id="session_id"
          label="Session"
          options={sessionOptions}
          placeholder={sessions ? 'Choisir une session' : 'Chargement…'}
          defaultValue=""
          required
        />
        <FieldRow>
          <TextField id="first_name" label="Prénom" maxLength={100} required />
          <TextField id="last_name" label="Nom" maxLength={100} required />
        </FieldRow>
        <FieldRow>
          <TextField id="birth_date" label="Date de naissance" type="date" required />
          <SelectField id="sex" label="Sexe" options={SEX_OPTIONS} placeholder="Choisir" defaultValue="" required />
        </FieldRow>
        <FieldRow>
          <TextField id="height_cm" label="Taille (cm)" type="number" min={50} max={250} step={0.1} required />
          <TextField id="weight_kg" label="Poids (kg)" type="number" min={10} max={300} step={0.1} required />
        </FieldRow>
        <TextField id="email" label="E-mail (facultatif)" icon="mail" type="email" maxLength={150} />
        <DialogActions onCancel={onClose} submitLabel="Ajouter le participant" loading={loading} />
      </form>
    </Dialog>
  )
}
