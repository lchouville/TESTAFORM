import { useState } from 'react'
import { fetchParticipants } from '../api/sessions'
import { useApi } from '../api/useApi'
import Alert from '../components/Alert'
import AppShell from '../components/AppShell'
import Button from '../components/Button'
import ItemCard, { ItemGrid } from '../components/ItemCard'
import ListToolbar, { FilterSelect, ListCount, SearchBox } from '../components/ListToolbar'
import Panel, { PageHead } from '../components/Panel'
import { AgeBadge, ParticipantStatus } from '../components/ParticipantBadges'
import { PARTICIPANT_STATUS } from '../labels'
import NewParticipantDialog from './NewParticipantDialog'

const STATUS_OPTIONS = Object.entries(PARTICIPANT_STATUS).map(([value, s]) => ({ value, label: s.label }))

export default function Participants({ user, onLogout }) {
  const { data, error, reload } = useApi(fetchParticipants)
  const [query, setQuery] = useState('')
  const [status, setStatus] = useState('')
  const [creating, setCreating] = useState(false)

  const q = query.trim().toLowerCase()
  const participants = (data ?? []).filter(
    (p) =>
      (!status || (status === 'tested') === p.tested) &&
      (!q || `${p.first_name} ${p.last_name}`.toLowerCase().includes(q) || p.session.toLowerCase().includes(q)),
  )

  return (
    <AppShell user={user} current="participants" onLogout={onLogout}>
      <PageHead
        title="Participants"
        subtitle={
          user.organization
            ? `Gérez les participants de votre club et suivez leur statut de test — ${user.organization}`
            : 'Participants de toutes les structures et leur statut de test'
        }
      />
      {error ? (
        <Alert>Impossible de charger les participants</Alert>
      ) : (
        <Panel>
          <ListToolbar
            actions={
              <>
                <FilterSelect label="Statut" value={status} onChange={setStatus} options={STATUS_OPTIONS} />
                {user.role !== 'accountant_reader' && (
                  <Button icon="plus" onClick={() => setCreating(true)}>
                    Nouveau participant
                  </Button>
                )}
              </>
            }
          >
            <SearchBox label="Rechercher un participant" value={query} onChange={setQuery} />
          </ListToolbar>

          <ItemGrid empty={data ? 'Aucun participant' : 'Chargement…'}>
            {participants.map((p) => (
              <ItemCard
                key={p.id}
                title={`${p.first_name} ${p.last_name}`}
                tag={<AgeBadge participant={p} />}
                sub={p.session}
                status={<ParticipantStatus tested={p.tested} />}
              />
            ))}
          </ItemGrid>
          {data && <ListCount count={participants.length} singular="participant" plural="participants" />}
        </Panel>
      )}
      {creating && (
        <NewParticipantDialog
          onClose={() => setCreating(false)}
          onCreated={() => {
            setCreating(false)
            reload()
          }}
        />
      )}
    </AppShell>
  )
}
