import { useState } from 'react'
import { importRows } from '../api/sessions'
import Alert from '../components/Alert'
import Badge from '../components/Badge'
import Button from '../components/Button'
import DataTable from '../components/DataTable'
import Dialog from '../components/Dialog'
import { SelectField } from '../components/TextField'
import { mapTable, readTable, templateCsv } from '../importFile'
import { IMPORT_KINDS } from '../importKinds'
import './ImportParticipantsDialog.css'

const LINE_STATUS = {
  new: { label: 'Nouveau', tone: 'blue' },
  updated: { label: 'Mis à jour', tone: 'navy' },
  duplicate: { label: 'Doublon', tone: 'gold' },
  error: { label: 'Erreur', tone: 'red' },
}

function downloadTemplate({ template, columns, example }) {
  const url = URL.createObjectURL(new Blob([templateCsv(columns, example)], { type: 'text/csv;charset=utf-8' }))
  const a = document.createElement('a')
  a.href = url
  a.download = template
  a.click()
  URL.revokeObjectURL(url)
}

// Import d'un fichier (CSV ou Excel) de sessions, de tests ou de barèmes : le
// serveur simule l'import pour l'aperçu exact, puis on confirme. kind : clé de
// IMPORT_KINDS.
export default function DataImportDialog({ kind, onClose, onDone }) {
  const cfg = IMPORT_KINDS[kind]
  const [noun, nouns] = cfg.noun
  const [parsed, setParsed] = useState(null) // { rows, lines, ignored }
  const [onDuplicate, setOnDuplicate] = useState('skip')
  const [preview, setPreview] = useState(null)
  const [result, setResult] = useState(null)
  const [error, setError] = useState(null)
  const [busy, setBusy] = useState(false)

  async function run(rows, dryRun, duplicate = onDuplicate) {
    setBusy(true)
    setError(null)
    try {
      const report = await importRows(cfg.path, rows, { dryRun, onDuplicate: duplicate })
      if (dryRun) setPreview(report)
      else setResult(report)
    } catch (err) {
      setError(err.message)
    } finally {
      setBusy(false)
    }
  }

  async function handleFile(event) {
    const file = event.target.files[0]
    setPreview(null)
    setParsed(null)
    setError(null)
    if (!file) return
    try {
      const { rows, lines, missing, ignored } = mapTable(await readTable(file), cfg.columns)
      if (missing.length) return setError(`Colonnes obligatoires manquantes : ${missing.join(', ')}`)
      if (!rows.length) return setError('Le fichier ne contient aucune ligne')
      setParsed({ rows, lines, ignored })
      run(rows, true)
    } catch {
      setError('Fichier illisible : utilisez un .csv ou un .xlsx')
    }
  }

  function chooseDuplicate(event) {
    setOnDuplicate(event.target.value)
    run(parsed.rows, true, event.target.value)
  }

  const plural = (n, one, many) => (n > 1 ? many : one)
  const count = preview ? preview.created + preview.updated : 0
  const lineRows = preview
    ? preview.lines.map((l) => ({ ...l, file_line: parsed.lines[l.index], name: parsed.rows[l.index][cfg.columns[0].key] || '—' }))
    : []

  return (
    <Dialog title={cfg.title} onClose={result ? onDone : onClose}>
      {error && <Alert>{error}</Alert>}

      {result ? (
        <>
          <Alert tone="success">
            Import terminé : {result.created} créé{result.created > 1 ? 'es' : ''}
            {result.updated > 0 && `, ${result.updated} mis à jour`}
            {result.skipped > 0 && `, ${result.skipped} doublon${result.skipped > 1 ? 's' : ''} ignoré${result.skipped > 1 ? 's' : ''}`}
            {result.errors > 0 && `, ${result.errors} ligne${result.errors > 1 ? 's' : ''} en erreur non importée${result.errors > 1 ? 's' : ''}`}.
          </Alert>
          <div className="dialog__actions">
            <Button onClick={onDone}>Fermer</Button>
          </div>
        </>
      ) : (
        <>
          <div className="field">
            <label htmlFor="import-file">Fichier (.csv ou .xlsx)</label>
            <input id="import-file" name="import-file" type="file" accept=".csv,.xlsx,text/csv" onChange={handleFile} />
            <p className="field__hint">{cfg.hint}</p>
            <Button variant="secondary" icon="download" onClick={() => downloadTemplate(cfg)}>
              Télécharger le modèle
            </Button>
          </div>

          {parsed?.ignored.length > 0 && <Alert tone="warning">Colonnes ignorées : {parsed.ignored.join(', ')}</Alert>}
          {busy && <p className="dialog__text">Analyse en cours…</p>}

          {preview && (
            <>
              <p className="import__summary">
                <Badge tone="blue">{preview.created} à créer</Badge>{' '}
                {preview.updated > 0 && <Badge tone="navy">{preview.updated} à mettre à jour</Badge>}{' '}
                <Badge tone="gold">{preview.skipped} doublon{plural(preview.skipped, '', 's')}</Badge>{' '}
                <Badge tone="red">{preview.errors} erreur{plural(preview.errors, '', 's')}</Badge>
              </p>
              {preview.skipped > 0 && (
                <SelectField
                  id="import-duplicates"
                  label={cfg.duplicateLabel}
                  options={[
                    { value: 'skip', label: 'Les ignorer' },
                    { value: 'update', label: 'Les mettre à jour' },
                  ]}
                  value={onDuplicate}
                  onChange={chooseDuplicate}
                />
              )}
              <div className="import__table">
                <DataTable
                  rowKey={(l) => l.index}
                  columns={[
                    { key: 'file_line', label: 'Ligne' },
                    { key: 'name', label: noun[0].toUpperCase() + noun.slice(1) },
                    {
                      key: 'status',
                      label: 'Résultat',
                      render: (l) => (
                        <>
                          <Badge tone={LINE_STATUS[l.status].tone}>{LINE_STATUS[l.status].label}</Badge>
                          {l.message && <span className="import__message"> {l.message}</span>}
                        </>
                      ),
                    },
                  ]}
                  rows={lineRows}
                />
              </div>
            </>
          )}

          <div className="dialog__actions">
            <Button variant="secondary" onClick={onClose}>
              Annuler
            </Button>
            <Button icon="check" disabled={!count || busy} onClick={() => run(parsed.rows, false)}>
              {preview ? `Importer ${count} ${plural(count, noun, nouns)}` : 'Importer'}
            </Button>
          </div>
        </>
      )}
    </Dialog>
  )
}
