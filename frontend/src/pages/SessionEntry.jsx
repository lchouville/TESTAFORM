import { useState } from 'react'
import { fetchEntrySheet, saveResult } from '../api/sessions'
import { useApi } from '../api/useApi'
import Alert from '../components/Alert'
import AppShell from '../components/AppShell'
import Badge from '../components/Badge'
import DataTable from '../components/DataTable'
import Icon from '../components/Icon'
import ListToolbar, { FilterSelect, ListCount, SearchBox } from '../components/ListToolbar'
import Panel, { PageHead } from '../components/Panel'
import { SelectField } from '../components/TextField'
import { formatDate, formatNumber, matchesWords, parsePerformance, unitLabel } from '../labels'
import { href } from '../router'
import './SessionEntry.css'
import './TestDetail.css'

// Cellule de saisie d'un résultat : enregistrée quand on quitte le champ.
function ResultCell({ sessionId, participant, test, initial, onSaved, disabled }) {
  const [text, setText] = useState(initial?.performance === undefined ? '' : formatNumber(initial.performance))
  const [level, setLevel] = useState(initial?.level ?? null)
  const [state, setState] = useState('idle') // idle | saving | saved | error
  const [error, setError] = useState(null)
  const [lastSaved, setLastSaved] = useState(text)

  async function commit() {
    if (text === lastSaved) return
    const value = parsePerformance(text)
    if (Number.isNaN(value)) {
      setState('error')
      return setError('Nombre attendu')
    }
    setState('saving')
    setError(null)
    try {
      const res = await saveResult(sessionId, participant.id, test.id, value)
      setLevel(res.level)
      setLastSaved(text)
      setState('saved')
      onSaved(participant.id, test.id, value, res.level)
    } catch (err) {
      setState('error')
      setError(err.message)
    }
  }

  const id = `perf-${participant.id}`
  return (
    <div className="entry-cell">
      <input
        id={id}
        className="entry-cell__input"
        inputMode="decimal"
        autoComplete="off"
        value={text}
        disabled={disabled}
        aria-label={`${test.name} — ${participant.first_name} ${participant.last_name} (${unitLabel(test.unit)})`}
        aria-invalid={state === 'error' || undefined}
        onChange={(e) => {
          setText(e.target.value)
          setState('idle')
        }}
        onBlur={commit}
        onKeyDown={(e) => e.key === 'Enter' && e.currentTarget.blur()}
      />
      <span className="entry-cell__status" aria-live="polite">
        {state === 'saving' && 'Enregistrement…'}
        {state === 'saved' && <Icon name="check" />}
        {state === 'error' && <span className="entry-cell__error">{error}</span>}
      </span>
      {state !== 'error' && level && <Badge tone={level.badge || 'grey'}>{level.label}</Badge>}
      {state !== 'error' && !level && lastSaved !== '' && <Badge>Hors barème</Badge>}
    </div>
  )
}

// Saisie des performances d'une session : un test à la fois, une ligne par
// participant ; le niveau est calculé par le serveur à chaque enregistrement.
export default function SessionEntry({ user, onLogout, id }) {
  const { data, error } = useApi(() => fetchEntrySheet(id), [id])
  const [testId, setTestId] = useState('')
  const [query, setQuery] = useState('')
  const [group, setGroup] = useState([])
  const [counts, setCounts] = useState({}) // `${participant}|${test}` -> résultat présent, après saisie

  const canEnter = user.role !== 'accountant_reader'
  const test = data?.tests.find((t) => t.id === testId) ?? data?.tests[0]
  const results = Object.fromEntries((data?.results ?? []).map((r) => [`${r.participant_id}|${r.test_id}`, r]))
  // Présence d'un résultat : saisie en cours de session sinon celle chargée.
  const has = (pid, tid) => (`${pid}|${tid}` in counts ? counts[`${pid}|${tid}`] : Boolean(results[`${pid}|${tid}`]))
  const locked = data?.session.status === 'closed'

  const groups = [...new Set((data?.participants ?? []).map((p) => p.group).filter(Boolean))]
    .sort((a, b) => a.localeCompare(b, 'fr'))
    .map((name) => ({ value: name, label: name }))
  if (data?.participants.some((p) => !p.group)) groups.unshift({ value: 'none', label: 'Sans groupe' })

  const participants = (data?.participants ?? []).filter(
    (p) => (!group.length || group.includes(p.group || 'none')) && matchesWords(query, p.first_name, p.last_name),
  )
  const filled = test ? (data?.participants ?? []).filter((p) => has(p.id, test.id)).length : 0

  const body = () => {
    if (!canEnter) return <Alert>La saisie des performances n’est pas ouverte à votre rôle</Alert>
    if (data.tests.length === 0)
      return <Alert tone="warning">Aucun test n’est choisi pour cette session : modifiez la session (page Sessions) pour en proposer.</Alert>
    if (data.participants.length === 0)
      return <Alert tone="warning">Cette session n’a pas encore de participants : ajoutez-les ou importez-les depuis la page Participants.</Alert>
    return (
      <Panel>
        <ListToolbar actions={<FilterSelect label="Groupe" value={group} onChange={setGroup} options={groups} />}>
          <SearchBox label="Rechercher un participant" value={query} onChange={setQuery} />
        </ListToolbar>
        <div className="entry-test">
          <SelectField
            id="entry-test"
            label="Test"
            options={data.tests.map((t) => ({ value: t.id, label: `${t.quality} · ${t.name}` }))}
            value={test.id}
            onChange={(e) => setTestId(e.target.value)}
          />
          <p className="entry-test__hint">
            Unité : <strong>{unitLabel(test.unit)}</strong> · {test.direction === 'lower_is_better' ? 'plus petit = meilleur' : 'plus grand = meilleur'} ·{' '}
            {filled}/{data.participants.length} saisi{filled > 1 ? 's' : ''}
          </p>
        </div>
        {locked && <Alert tone="warning">Cette session est terminée : les résultats ne sont plus modifiables.</Alert>}
        <DataTable
          rowKey={(p) => p.id}
          empty="Aucun participant"
          columns={[
            { key: 'name', label: 'Participant', render: (p) => `${p.first_name} ${p.last_name}` },
            { key: 'group', label: 'Groupe', render: (p) => p.group || '—' },
            {
              key: 'perf',
              label: `Performance (${unitLabel(test.unit).toLowerCase()})`,
              render: (p) => (
                <ResultCell
                  key={`${p.id}|${test.id}`}
                  sessionId={id}
                  participant={p}
                  test={test}
                  initial={results[`${p.id}|${test.id}`]}
                  disabled={locked}
                  onSaved={(pid, tid, value) => setCounts((c) => ({ ...c, [`${pid}|${tid}`]: value !== null }))}
                />
              ),
            },
          ]}
          rows={participants}
        />
        <ListCount count={participants.length} singular="participant" plural="participants" />
      </Panel>
    )
  }

  return (
    <AppShell user={user} current="sessions" onLogout={onLogout}>
      <a className="back-link" href={href('sessions')}>
        <Icon name="chevronLeft" />
        Toutes les sessions
      </a>
      {error ? (
        <Alert>{error.status === 404 ? 'Cette session n’existe pas' : 'Impossible de charger la session'}</Alert>
      ) : !data ? (
        <p>Chargement…</p>
      ) : (
        <>
          <PageHead title={`Saisie — ${data.session.name}`} subtitle={`Session du ${formatDate(data.session.date)}`} />
          {body()}
        </>
      )}
    </AppShell>
  )
}
