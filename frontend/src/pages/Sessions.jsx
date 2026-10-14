import { useState } from 'react'
import { fetchSessions } from '../api/sessions'
import { useApi } from '../api/useApi'
import Alert from '../components/Alert'
import AppShell from '../components/AppShell'
import Badge from '../components/Badge'
import Button from '../components/Button'
import ItemCard, { ItemGrid } from '../components/ItemCard'
import ListToolbar, { FilterSelect, ListCount, SearchBox } from '../components/ListToolbar'
import Panel, { PageHead } from '../components/Panel'
import { formatDate, SESSION_CATEGORY, SESSION_STATUS } from '../labels'

const STATUS_OPTIONS = Object.entries(SESSION_STATUS).map(([value, s]) => ({ value, label: s.label }))

export default function Sessions({ user, onLogout }) {
  const { data, error } = useApi(fetchSessions)
  const [query, setQuery] = useState('')
  const [status, setStatus] = useState('')

  const q = query.trim().toLowerCase()
  const sessions = (data ?? []).filter(
    (s) => (!status || s.status === status) && (!q || s.name.toLowerCase().includes(q) || s.location.toLowerCase().includes(q)),
  )
  const multiOrg = user.role !== 'delegate_user'

  return (
    <AppShell user={user} current="sessions" onLogout={onLogout}>
      <PageHead
        title="Sessions"
        subtitle={user.organization ? `Gérez les sessions de test de votre club — ${user.organization}` : 'Sessions de test de toutes les structures'}
      />
      {error ? (
        <Alert>Impossible de charger les sessions</Alert>
      ) : (
        <Panel>
          <ListToolbar
            actions={
              <>
                <FilterSelect label="Statut" value={status} onChange={setStatus} options={STATUS_OPTIONS} />
                {user.role !== 'accountant_reader' && (
                  <Button icon="plus" disabled title="Bientôt disponible (S3)">
                    Nouvelle session
                  </Button>
                )}
              </>
            }
          >
            <SearchBox label="Rechercher une session" value={query} onChange={setQuery} />
          </ListToolbar>

          <ItemGrid empty={data ? 'Aucune session' : 'Chargement…'}>
            {sessions.map((s) => (
              <ItemCard
                key={s.id}
                title={s.name}
                tag={<Badge>{SESSION_CATEGORY[s.category] ?? s.category}</Badge>}
                sub={[formatDate(s.date), `${s.participants} participant${s.participants > 1 ? 's' : ''}`, multiOrg && s.organization]
                  .filter(Boolean)
                  .join(' · ')}
                status={<Badge tone={SESSION_STATUS[s.status]?.tone}>{SESSION_STATUS[s.status]?.label ?? s.status}</Badge>}
              />
            ))}
          </ItemGrid>
          {data && <ListCount count={sessions.length} singular="session" plural="sessions" />}
        </Panel>
      )}
    </AppShell>
  )
}
