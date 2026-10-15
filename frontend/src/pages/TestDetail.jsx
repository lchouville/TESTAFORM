import { useState } from 'react'
import { deleteGrid, deleteTest, fetchTest } from '../api/tests'
import { useApi } from '../api/useApi'
import Alert from '../components/Alert'
import AppShell from '../components/AppShell'
import Badge from '../components/Badge'
import Button from '../components/Button'
import ConfirmDialog from '../components/ConfirmDialog'
import DataTable from '../components/DataTable'
import Icon from '../components/Icon'
import ListToolbar, { FilterSelect, ListCount } from '../components/ListToolbar'
import PageTabs from '../components/PageTabs'
import Panel, { PageHead } from '../components/Panel'
import { ageBandOptions, formatNumber, qualityTone, SEX, unitLabel } from '../labels'
import { href } from '../router'
import GridFormDialog from './GridFormDialog'
import TestFormDialog from './TestFormDialog'
import './TestDetail.css'

// Une étape / consigne par ligne en base.
function lines(text) {
  return text.split('\n').map((l) => l.trim()).filter(Boolean)
}

export default function TestDetail({ user, onLogout, id, tab }) {
  const { data: test, error, reload } = useApi(() => fetchTest(id), [id])
  const current = tab === 'baremes' ? 'baremes' : 'description'
  // null, 'edit' ou 'delete' : fenêtre ouverte
  const [dialog, setDialog] = useState(null)
  const isAdmin = user.role === 'league_admin'

  return (
    <AppShell user={user} current="tests" onLogout={onLogout}>
      <a className="back-link" href={href('tests')}>
        <Icon name="chevronLeft" />
        Tous les tests
      </a>
      {error ? (
        <Alert>{error.status === 404 ? 'Ce test n’existe pas' : 'Impossible de charger le test'}</Alert>
      ) : (
        <>
          <PageHead
            title={test ? `Test — ${test.name}` : 'Test'}
            subtitle={test && `${test.quality} · ${test.rules} règle${test.rules > 1 ? 's' : ''} de notation`}
            actions={
              isAdmin &&
              test && (
                <div className="panel__actions">
                  <Button variant="secondary" icon="trash" onClick={() => setDialog('delete')}>
                    Supprimer
                  </Button>
                  <Button icon="settings" onClick={() => setDialog('edit')}>
                    Modifier le test
                  </Button>
                </div>
              )
            }
          />
          <PageTabs
            current={current}
            tabs={[
              { id: 'description', label: 'Description', href: href('tests', id) },
              { id: 'baremes', label: 'Barèmes', href: href('tests', id, 'baremes') },
            ]}
          />
          {test &&
            (current === 'baremes' ? (
              <Grids test={test} canEdit={isAdmin} onChange={reload} />
            ) : (
              <Description test={test} />
            ))}
        </>
      )}
      {dialog === 'edit' && (
        <TestFormDialog
          test={test}
          onClose={() => setDialog(null)}
          onSaved={() => {
            setDialog(null)
            reload()
          }}
        />
      )}
      {dialog === 'delete' && (
        <ConfirmDialog
          title="Supprimer le test"
          onConfirm={() => deleteTest(test.id)}
          onClose={() => setDialog(null)}
          onDone={() => {
            window.location.hash = href('tests')
          }}
        >
          Supprimer définitivement « {test.name} »
          {test.rules > 0 && ` et ses ${test.rules} règle${test.rules > 1 ? 's' : ''} de barème`} ? Cette action est
          irréversible.
        </ConfirmDialog>
      )}
    </AppShell>
  )
}

function Description({ test }) {
  return (
    <>
      <Panel title="Vidéo de démonstration">
        {test.video_url ? (
          <p className="panel__body">
            <a href={test.video_url} target="_blank" rel="noopener noreferrer">
              Voir le test en vidéo
            </a>
          </p>
        ) : (
          <div className="media-placeholder">
            <Icon name="video" />
            <div className="media-placeholder__title">Aucune vidéo pour le moment</div>
            <div className="media-placeholder__sub">Le lien vers la vidéo de démonstration s’affichera ici</div>
          </div>
        )}
      </Panel>

      <Panel title="Informations générales">
        <dl className="info-grid">
          <div className="info-item">
            <dt>Qualité physique</dt>
            <dd><Badge tone={qualityTone(test.quality)}>{test.quality}</Badge></dd>
          </div>
          <div className="info-item">
            <dt>Unité de mesure</dt>
            <dd>{unitLabel(test.unit)}</dd>
          </div>
          <div className="info-item">
            <dt>Matériel requis</dt>
            <dd>{test.equipment || '—'}</dd>
          </div>
          <div className="info-item">
            <dt>Meilleur résultat</dt>
            <dd>{test.direction === 'lower_is_better' ? 'Le plus bas' : 'Le plus haut'}</dd>
          </div>
        </dl>
      </Panel>

      {test.description && (
        <Panel title="Protocole de passation">
          <ol className="steps">
            {lines(test.description).map((step, i) => (
              <li key={i}>
                <span className="steps__num" aria-hidden="true">{i + 1}</span>
                <p>{step}</p>
              </li>
            ))}
          </ol>
        </Panel>
      )}

      {test.instructions && (
        <Panel title="Consignes de passation">
          <ul className="tips">
            {lines(test.instructions).map((tip, i) => (
              <li key={i}>
                <Icon name="check" />
                <p>{tip}</p>
              </li>
            ))}
          </ul>
        </Panel>
      )}
    </>
  )
}

function Grids({ test, canEdit, onChange }) {
  const [sex, setSex] = useState([])
  const [level, setLevel] = useState([])
  const [ageBand, setAgeBand] = useState([])
  // null, { mode: 'create' }, { mode: 'edit', grid } ou { mode: 'delete', grid }
  const [dialog, setDialog] = useState(null)
  const closeAndReload = () => {
    setDialog(null)
    onChange()
  }

  const levels = [...new Map(test.grids.map((g) => [g.level_order, g.level])).entries()].map(([value, label]) => ({
    value: String(value),
    label,
  }))
  const rows = test.grids.filter(
    (g) =>
      (!sex.length || sex.includes(g.sex)) &&
      (!ageBand.length || ageBand.includes(g.age_band)) &&
      (!level.length || level.includes(String(g.level_order))),
  )

  const columns = [
    { key: 'sex', label: 'Genre', render: (g) => SEX[g.sex] },
    { key: 'age', label: 'Âge', render: (g) => `${g.age_band} ans` },
    { key: 'level', label: 'Niveau', render: (g) => <Badge tone={g.level_badge || 'grey'}>{g.level}</Badge> },
    {
      key: 'condition',
      label: 'Condition',
      render: (g) => `${g.comparator === '<=' ? '≤' : '≥'} ${formatNumber(g.threshold)} ${test.unit}`,
    },
  ]
  if (canEdit) {
    columns.push({
      key: 'actions',
      label: <span className="visually-hidden">Actions</span>,
      render: (g) => (
        <div className="grid-actions">
          <Button variant="ghost" icon="edit" aria-label="Modifier la règle" onClick={() => setDialog({ mode: 'edit', grid: g })} />
          <Button variant="ghost" icon="trash" aria-label="Supprimer la règle" onClick={() => setDialog({ mode: 'delete', grid: g })} />
        </div>
      ),
    })
  }

  return (
    <Panel>
      <ListToolbar
        actions={
          <>
            <FilterSelect
              label="Genre"
              value={sex}
              onChange={setSex}
              options={Object.entries(SEX).map(([value, label]) => ({ value, label }))}
            />
            <FilterSelect
              label="Âge"
              value={ageBand}
              onChange={setAgeBand}
              options={ageBandOptions(test.grids.map((g) => g.age_band))}
            />
            <FilterSelect label="Niveau" value={level} onChange={setLevel} options={levels} />
            {canEdit && (
              <Button icon="plus" onClick={() => setDialog({ mode: 'create' })}>
                Nouvelle règle
              </Button>
            )}
          </>
        }
      />
      <DataTable
        columns={columns}
        rows={rows}
        rowKey={(g) => g.id}
        empty="Aucune règle de barème"
      />
      <ListCount count={rows.length} singular="règle" plural="règles" />
      {(dialog?.mode === 'create' || dialog?.mode === 'edit') && (
        <GridFormDialog test={test} grid={dialog.grid} onClose={() => setDialog(null)} onSaved={closeAndReload} />
      )}
      {dialog?.mode === 'delete' && (
        <ConfirmDialog
          title="Supprimer la règle"
          onConfirm={() => deleteGrid(dialog.grid.id)}
          onClose={() => setDialog(null)}
          onDone={closeAndReload}
        >
          Supprimer la règle « {dialog.grid.level} » ({SEX[dialog.grid.sex]}, {dialog.grid.age_band} ans) ? Cette action
          est irréversible.
        </ConfirmDialog>
      )}
    </Panel>
  )
}
