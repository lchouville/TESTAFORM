import { useState } from 'react'
import { fetchOrganizations, fetchSessions, importParticipants } from '../api/sessions'
import { useApi } from '../api/useApi'
import Alert from '../components/Alert'
import Badge from '../components/Badge'
import Button from '../components/Button'
import DataTable from '../components/DataTable'
import Dialog from '../components/Dialog'
import { SelectField } from '../components/TextField'
import { formatDate } from '../labels'
import { mapTable, readTable, templateCsv } from '../importFile'
import './ImportParticipantsDialog.css'

const LINE_STATUS = {
  new: { label: 'Nouveau', tone: 'blue' },
  updated: { label: 'Mis à jour', tone: 'navy' },
  duplicate: { label: 'Doublon', tone: 'gold' },
  error: { label: 'Erreur', tone: 'red' },
}

function downloadTemplate() {
  const url = URL.createObjectURL(new Blob([templateCsv()], { type: 'text/csv;charset=utf-8' }))
  const a = document.createElement('a')
  a.href = url
  a.download = 'modele-import-participants.csv'
  a.click()
  URL.revokeObjectURL(url)
}

// Import de participants : fichier (CSV ou Excel), session facultative (sans
// session, les personnes sont ajoutées à leur structure seulement), aperçu exact
// de ce qui sera fait (le serveur simule l'import), gestion des doublons, puis
// confirmation. presetSessionId : session choisie d'avance (page d'une session).
export default function ImportParticipantsDialog({ presetSessionId, onClose, onDone }) {
  const { data: sessions } = useApi(fetchSessions)
  const open = (sessions ?? []).filter((s) => s.status !== 'closed')
  const { data: orgs } = useApi(fetchOrganizations)
  const [sessionId, setSessionId] = useState(presetSessionId ?? '')
  const [orgId, setOrgId] = useState('')
  // Sans session, l'administrateur de la Ligue choisit la structure (un délégué n'en a qu'une).
  const needsOrg = (orgs?.length ?? 0) > 1
  const readyFor = (session, org) => Boolean(session) || !needsOrg || Boolean(org)
  const [parsed, setParsed] = useState(null) // { fileName, rows, lines, ignored }
  const [onDuplicate, setOnDuplicate] = useState('skip')
  const [preview, setPreview] = useState(null)
  const [result, setResult] = useState(null)
  const [error, setError] = useState(null)
  const [busy, setBusy] = useState(false)

  async function run(rows, dryRun, duplicate = onDuplicate, session = sessionId, org = orgId) {
    setBusy(true)
    setError(null)
    try {
      const report = await importParticipants(session, rows, { dryRun, onDuplicate: duplicate, organizationId: session ? undefined : org || orgs?.[0]?.id })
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
      const { rows, lines, missing, ignored } = mapTable(await readTable(file))
      if (missing.length) return setError(`Colonnes obligatoires manquantes : ${missing.join(', ')}`)
      if (!rows.length) return setError('Le fichier ne contient aucune ligne')
      setParsed({ fileName: file.name, rows, lines, ignored })
      if (readyFor(sessionId, orgId)) run(rows, true)
    } catch {
      setError('Fichier illisible : utilisez un .csv ou un .xlsx')
    }
  }

  function chooseSession(event) {
    setSessionId(event.target.value)
    setPreview(null)
    if (parsed && readyFor(event.target.value, orgId)) run(parsed.rows, true, onDuplicate, event.target.value)
  }

  function chooseOrg(event) {
    setOrgId(event.target.value)
    setPreview(null)
    if (parsed && readyFor(sessionId, event.target.value)) run(parsed.rows, true, onDuplicate, sessionId, event.target.value)
  }

  function chooseDuplicate(event) {
    setOnDuplicate(event.target.value)
    run(parsed.rows, true, event.target.value)
  }

  const canImport = preview && preview.created + preview.updated > 0 && !busy
  const lineRows = preview
    ? preview.lines.map((l) => ({ ...l, file_line: parsed.lines[l.index], name: `${parsed.rows[l.index].first_name} ${parsed.rows[l.index].last_name}`.trim() }))
    : []

  return (
    <Dialog title="Importer des participants" onClose={result ? onDone : onClose}>
      {error && <Alert>{error}</Alert>}

      {result ? (
        <>
          <Alert tone="success">
            Import terminé : {result.created} créé{result.created > 1 ? 's' : ''}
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
          <SelectField
            id="import-session"
            label="Session (facultatif)"
            placeholder={sessions ? 'Aucune : ajouter à la structure seulement' : 'Chargement…'}
            options={open.map((s) => ({ value: s.id, label: `${s.name} · ${formatDate(s.date)}` }))}
            value={sessionId}
            onChange={chooseSession}
          />
          {!sessionId && needsOrg && (
            <SelectField
              id="import-org"
              label="Structure"
              placeholder="Choisir une structure"
              options={orgs.map((o) => ({ value: o.id, label: o.name }))}
              value={orgId}
              onChange={chooseOrg}
            />
          )}
          <div className="field">
            <label htmlFor="import-file">Fichier (.csv ou .xlsx)</label>
            <input id="import-file" name="import-file" type="file" accept=".csv,.xlsx,text/csv" onChange={handleFile} />
            <p className="field__hint">
              Obligatoires : nom, prénom, date de naissance, sexe, taille, poids. Facultatives : email, structure,
              groupe / classe, licencié, sport. Le groupe est créé s'il n'existe pas.
            </p>
            <Button variant="secondary" icon="upload" onClick={downloadTemplate}>
              Télécharger le modèle
            </Button>
          </div>

          {parsed?.ignored.length > 0 && (
            <Alert tone="warning">Colonnes ignorées : {parsed.ignored.join(', ')}</Alert>
          )}
          {parsed && !readyFor(sessionId, orgId) && <p className="dialog__text">Choisissez une structure pour voir l'aperçu.</p>}
          {busy && <p className="dialog__text">Analyse en cours…</p>}

          {preview && (
            <>
              <p className="import__summary">
                <Badge tone="blue">{preview.created} à créer</Badge>{' '}
                {preview.updated > 0 && <Badge tone="navy">{preview.updated} à mettre à jour</Badge>}{' '}
                <Badge tone="gold">{preview.skipped} doublon{preview.skipped > 1 ? 's' : ''}</Badge>{' '}
                <Badge tone="red">{preview.errors} erreur{preview.errors > 1 ? 's' : ''}</Badge>
              </p>
              {preview.skipped > 0 && (
                <SelectField
                  id="import-duplicates"
                  label="Participants déjà présents (même nom et date de naissance)"
                  options={[
                    { value: 'skip', label: 'Les ignorer' },
                    { value: 'update', label: 'Mettre à jour leur fiche' },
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
                    { key: 'name', label: 'Participant' },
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
            <Button icon="check" disabled={!canImport} onClick={() => run(parsed.rows, false)}>
              {preview ? `Importer ${preview.created + preview.updated} participant${preview.created + preview.updated > 1 ? 's' : ''}` : 'Importer'}
            </Button>
          </div>
        </>
      )}
    </Dialog>
  )
}
