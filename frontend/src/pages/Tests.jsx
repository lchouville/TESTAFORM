import { useState } from 'react'
import { fetchTests } from '../api/tests'
import { useApi } from '../api/useApi'
import Alert from '../components/Alert'
import AppShell from '../components/AppShell'
import Badge from '../components/Badge'
import Button from '../components/Button'
import ItemCard, { ItemGrid } from '../components/ItemCard'
import ListToolbar, { FilterSelect, ListCount, SearchBox } from '../components/ListToolbar'
import Panel, { PageHead } from '../components/Panel'
import { qualityTone } from '../labels'
import { href } from '../router'
import TestFormDialog from './TestFormDialog'

export default function Tests({ user, onLogout }) {
  const { data, error } = useApi(fetchTests)
  const [query, setQuery] = useState('')
  const [quality, setQuality] = useState([])
  const [creating, setCreating] = useState(false)

  const qualities = [...new Set((data ?? []).map((t) => t.quality))].map((q) => ({ value: q, label: q }))
  const q = query.trim().toLowerCase()
  const tests = (data ?? []).filter((t) => (!quality.length || quality.includes(t.quality)) && (!q || t.name.toLowerCase().includes(q)))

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
