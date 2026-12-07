import { useState } from 'react'
import { createGrid, fetchGridOptions, updateGrid } from '../api/tests'
import { useApi } from '../api/useApi'
import Alert from '../components/Alert'
import Dialog, { DialogActions, FieldRow } from '../components/Dialog'
import TextField, { SelectField, TextAreaField } from '../components/TextField'
import { SEX, unitLabel } from '../labels'

const SEX_OPTIONS = Object.entries(SEX).map(([value, label]) => ({ value, label }))

// Règle de barème d'un test (admin Ligue) : ajout, ou modification quand
// `grid` est fourni. Le comparateur suit le sens de notation du test.
export default function GridFormDialog({ test, grid, onClose, onSaved }) {
  const { data: options } = useApi(fetchGridOptions)
  const [error, setError] = useState(null)
  const [loading, setLoading] = useState(false)

  async function handleSubmit(event) {
    event.preventDefault()
    const form = Object.fromEntries(new FormData(event.currentTarget))
    const body = { ...form, threshold: Number(form.threshold) }
    setError(null)
    setLoading(true)
    try {
      if (grid) await updateGrid(grid.id, body)
      else await createGrid(test.id, body)
      onSaved()
    } catch (err) {
      setError(err.message)
      setLoading(false)
    }
  }

  const comparator = test.direction === 'lower_is_better' ? '≤' : '≥'

  return (
    <Dialog title={grid ? 'Modifier la règle' : 'Nouvelle règle de barème'} onClose={onClose}>
      <form onSubmit={handleSubmit}>
        {error && <Alert>{error}</Alert>}
        <FieldRow>
          <SelectField id="sex" label="Genre" options={SEX_OPTIONS} placeholder="Choisir" defaultValue={grid?.sex ?? ''} required />
          {/* key : le defaultValue d'un select n'est lu qu'au montage, on
              attend donc les options avant de le monter. */}
          <SelectField
            key={options ? 'ready' : 'loading'}
            id="age_band"
            label="Tranche d'âge"
            options={(options?.age_bands ?? []).map((code) => ({ value: code, label: `${code} ans` }))}
            placeholder={options ? 'Choisir' : 'Chargement…'}
            defaultValue={grid?.age_band ?? ''}
            required
          />
        </FieldRow>
        <FieldRow>
          <SelectField
            key={options ? 'ready' : 'loading'}
            id="level_id"
            label="Niveau"
            options={(options?.levels ?? []).map((l) => ({ value: l.id, label: `${l.level_order} — ${l.label}` }))}
            placeholder={options ? 'Choisir' : 'Chargement…'}
            defaultValue={grid?.level_id ?? ''}
            required
          />
          <TextField
            id="threshold"
            label={`Seuil (${comparator}, ${unitLabel(test.unit).toLowerCase()})`}
            type="number"
            min={0}
            step={0.01}
            defaultValue={grid?.threshold}
            required
          />
        </FieldRow>
        <TextAreaField id="recommendations" label="Recommandations (facultatif)" defaultValue={grid?.recommendations} />
        <DialogActions onCancel={onClose} submitLabel={grid ? 'Enregistrer' : 'Ajouter la règle'} loading={loading} />
      </form>
    </Dialog>
  )
}
