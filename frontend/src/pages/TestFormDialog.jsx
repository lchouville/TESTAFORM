import { useState } from 'react'
import { createTest, fetchQualities, updateTest } from '../api/tests'
import { useApi } from '../api/useApi'
import Alert from '../components/Alert'
import Dialog, { DialogActions, FieldRow } from '../components/Dialog'
import TextField, { SelectField, TextAreaField } from '../components/TextField'
import { unitLabel } from '../labels'

const UNIT_OPTIONS = ['nbre', 'sec', 'cm', 'm', 'kg'].map((u) => ({ value: u, label: unitLabel(u) }))
const DIRECTION_OPTIONS = [
  { value: 'higher_is_better', label: 'Plus haut = meilleur' },
  { value: 'lower_is_better', label: 'Plus bas = meilleur' },
]

// Fiche d'un test (admin Ligue) : ajout au catalogue, ou modification
// quand `test` est fourni. Les barèmes se gèrent à part.
export default function TestFormDialog({ test, onClose, onSaved }) {
  const { data: qualities } = useApi(fetchQualities)
  const [error, setError] = useState(null)
  const [loading, setLoading] = useState(false)

  async function handleSubmit(event) {
    event.preventDefault()
    const form = Object.fromEntries(new FormData(event.currentTarget))
    setError(null)
    setLoading(true)
    try {
      const { id } = test ? await updateTest(test.id, form) : await createTest(form)
      onSaved(id)
    } catch (err) {
      setError(err.message)
      setLoading(false)
    }
  }

  return (
    <Dialog title={test ? 'Modifier le test' : 'Nouveau test'} onClose={onClose}>
      <form onSubmit={handleSubmit}>
        {error && <Alert>{error}</Alert>}
        <TextField id="name" label="Nom du test" maxLength={150} defaultValue={test?.name} required />
        {/* key : le defaultValue d'un select n'est lu qu'au montage, on
            attend donc les options avant de le monter. */}
        <SelectField
          key={qualities ? 'ready' : 'loading'}
          id="quality_id"
          label="Qualité physique"
          options={(qualities ?? []).map((q) => ({ value: q.id, label: q.name }))}
          placeholder={qualities ? 'Choisir une qualité' : 'Chargement…'}
          defaultValue={test?.quality_id ?? ''}
          required
        />
        <FieldRow>
          <SelectField id="unit" label="Unité" options={UNIT_OPTIONS} placeholder="Choisir" defaultValue={test?.unit ?? ''} required />
          <SelectField
            id="direction"
            label="Notation"
            options={DIRECTION_OPTIONS}
            placeholder="Choisir"
            defaultValue={test?.direction ?? ''}
            required
          />
        </FieldRow>
        <TextAreaField id="description" label="Description" defaultValue={test?.description} />
        <TextAreaField id="instructions" label="Consignes" defaultValue={test?.instructions} />
        <TextField id="equipment" label="Matériel" defaultValue={test?.equipment} />
        <TextField
          id="video_url"
          label="Lien vidéo (facultatif)"
          icon="video"
          type="url"
          maxLength={500}
          hint="YouTube, Vimeo, Dailymotion ou fichier .mp4 / .webm : lu directement sur la page du test"
          defaultValue={test?.video_url}
        />
        <DialogActions onCancel={onClose} submitLabel={test ? 'Enregistrer' : 'Ajouter le test'} loading={loading} />
      </form>
    </Dialog>
  )
}
