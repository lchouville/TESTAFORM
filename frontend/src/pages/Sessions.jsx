import { useState } from 'react'
import { deleteSession, fetchSessions } from '../api/sessions'
import { useApi } from '../api/useApi'
import Alert from '../components/Alert'
import AppShell from '../components/AppShell'
import Badge from '../components/Badge'
import Button from '../components/Button'
import DownloadLinks from '../components/DownloadLinks'
import ConfirmDialog from '../components/ConfirmDialog'
import ItemCard, { ItemGrid } from '../components/ItemCard'
import ListToolbar, { FilterSelect, ListCount, SearchBox } from '../components/ListToolbar'
import Panel, { PageHead } from '../components/Panel'
import { formatDate, matchesWords, SESSION_CATEGORY, SESSION_STATUS } from '../labels'
import { href } from '../router'
import DataImportDialog from './DataImportDialog'
import SessionFormDialog from './SessionFormDialog'

const STATUS_OPTIONS = Object.entries(SESSION_STATUS).map(([value, s]) => ({ value, label: s.label }))

// startCreating : ouvre directement le formulaire (raccourci #/sessions/new).
export default function Sessions({ user, onLogout, startCreating }) {
  const { data, error, reload } = useApi(fetchSessions)
  const [query, setQuery] = useState('')
  const [status, setStatus] = useState([])

  const sessions = (data ?? []).filter(
    (s) => (!status.length || status.includes(s.status)) && matchesWords(query, s.name, s.location),
  )
  const multiOrg = user.role !== 'delegate_user'
  const canEdit = user.role !== 'accountant_reader'
  // null, { mode: 'create' }, { mode: 'edit', session } ou { mode: 'delete', session }
  const [dialog, setDialog] = useState(startCreating ? { mode: 'create' } : null)
  const closeAndReload = () => {
    setDialog(null)
    reload()
  }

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
                <DownloadLinks kind="sessions" noun="les sessions" />
                {canEdit && (
                  <Button variant="secondary" icon="upload" onClick={() => setDialog({ mode: 'import' })}>
                    Importer
                  </Button>
                )}
                {canEdit && (
                  <Button icon="plus" onClick={() => setDialog({ mode: 'create' })}>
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
                title={<a className="item-card__name" href={href('sessions', s.id)}>{s.name}</a>}
                tag={<Badge>{SESSION_CATEGORY[s.category] ?? s.category}</Badge>}
                sub={[formatDate(s.date), `${s.participants} participant${s.participants > 1 ? 's' : ''}`, `${s.tests} test${s.tests > 1 ? 's' : ''}`, multiOrg && s.organization]
                  .filter(Boolean)
                  .join(' · ')}
                status={<Badge tone={SESSION_STATUS[s.status]?.tone}>{SESSION_STATUS[s.status]?.label ?? s.status}</Badge>}
                actions={
                  canEdit && (
                    <>
                      {s.status !== 'closed' && (
                        <Button
                          variant="secondary"
                          icon="clipboard"
                          aria-label={`Saisir les résultats de la session ${s.name}`}
                          onClick={() => (window.location.hash = href('sessions', s.id, 'saisie'))}
                        >
                          Saisir les résultats
                        </Button>
                      )}
                      {s.status !== 'closed' && (
                        <Button
                          variant="secondary"
                          icon="edit"
                          aria-label={`Modifier la session ${s.name}`}
                          onClick={() => setDialog({ mode: 'edit', session: s })}
                        >
                          Modifier
                        </Button>
                      )}
                      <Button
                        variant="ghost"
                        icon="trash"
                        aria-label={`Supprimer la session ${s.name}`}
                        onClick={() => setDialog({ mode: 'delete', session: s })}
                      />
                    </>
                  )
                }
              />
            ))}
          </ItemGrid>
          {data && <ListCount count={sessions.length} singular="session" plural="sessions" />}
        </Panel>
      )}
      {(dialog?.mode === 'create' || dialog?.mode === 'edit') && (
        <SessionFormDialog
          user={user}
          sessionId={dialog.session?.id}
          onClose={() => setDialog(null)}
          onSaved={closeAndReload}
        />
      )}
      {dialog?.mode === 'delete' && (
        <ConfirmDialog
          title="Supprimer la session"
          onConfirm={() => deleteSession(dialog.session.id)}
          onClose={() => setDialog(null)}
          onDone={closeAndReload}
        >
          Supprimer définitivement « {dialog.session.name} » ? Ses participants restent dans leur structure.
          Cette action est irréversible.
        </ConfirmDialog>
      )}
      {dialog?.mode === 'import' && <DataImportDialog kind="sessions" onClose={() => setDialog(null)} onDone={closeAndReload} />}
    </AppShell>
  )
}
