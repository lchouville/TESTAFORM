import { useState } from 'react'
import { fetchTests } from '../api/tests'
import { useApi } from '../api/useApi'
import Alert from '../components/Alert'
import AppShell from '../components/AppShell'
import Badge from '../components/Badge'
import Button from '../components/Button'
import DownloadLinks from '../components/DownloadLinks'
import ItemCard, { ItemGrid } from '../components/ItemCard'
import ListToolbar, { FilterSelect, ListCount, SearchBox } from '../components/ListToolbar'
import Panel, { PageHead } from '../components/Panel'
import { matchesWords, qualityTone } from '../labels'
import { href } from '../router'
import DataImportDialog from './DataImportDialog'
import TestFormDialog from './TestFormDialog'

export default function Tests({ user, onLogout }) {
  const { data, error, reload } = useApi(fetchTests)
  const [query, setQuery] = useState('')
  const [quality, setQuality] = useState([])
  const [creating, setCreating] = useState(false)
  const [importing, setImporting] = useState(null) // 'tests' | 'grids'

  const qualities = [...new Set((data ?? []).map((t) => t.quality))].map((q) => ({ value: q, label: q }))
  const tests = (data ?? []).filter((t) => (!quality.length || quality.includes(t.quality)) && matchesWords(query, t.name))

  return (
    <AppShell user={user} current="tests" onLogout={onLogout}>
      <PageHead
        title="Tests"
        subtitle={`Catalogue des tests physiques utilisés pour les évaluations${data ? ` — ${data.length} tests` : ''}`}
      />
      {error ? (
        <Alert>Impossible de charger les tests</Alert>
      ) : (
        <Panel>
          <ListToolbar
            actions={
              <>
                <FilterSelect label="Qualité" value={quality} onChange={setQuality} options={qualities} allLabel="Toutes" />
                <DownloadLinks kind="tests" noun="les tests" label="Tests" />
                <DownloadLinks kind="grids" noun="les barèmes" label="Barèmes" />
                {user.role === 'league_admin' && (
                  <>
                    <Button variant="secondary" icon="upload" onClick={() => setImporting('tests')}>
                      Importer des tests
                    </Button>
                    <Button variant="secondary" icon="upload" onClick={() => setImporting('grids')}>
                      Importer des barèmes
                    </Button>
                  </>
                )}
                {user.role === 'league_admin' && (
                  <Button icon="plus" onClick={() => setCreating(true)}>
                    Nouveau test
                  </Button>
                )}
              </>
            }
          >
            <SearchBox label="Rechercher un test" value={query} onChange={setQuery} />
          </ListToolbar>

          <ItemGrid empty={data ? 'Aucun test' : 'Chargement…'}>
            {tests.map((t) => (
              <ItemCard
                key={t.id}
                href={href('tests', t.id)}
                title={t.name}
                tag={<Badge tone={qualityTone(t.quality)}>{t.quality}</Badge>}
                sub={`${t.rules} règle${t.rules > 1 ? 's' : ''} de barème`}
              />
            ))}
          </ItemGrid>
          {data && <ListCount count={tests.length} singular="test" plural="tests" />}
        </Panel>
      )}
      {importing && (
        <DataImportDialog
          kind={importing}
          onClose={() => setImporting(null)}
          onDone={() => {
            setImporting(null)
            reload()
          }}
        />
      )}
      {creating && (
        <TestFormDialog
          onClose={() => setCreating(false)}
          onSaved={(id) => {
            window.location.hash = href('tests', id)
          }}
        />
      )}
    </AppShell>
  )
}
