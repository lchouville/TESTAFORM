import { useState } from 'react'
import { deleteGroup, fetchAllGroups } from '../api/sessions'
import { useApi } from '../api/useApi'
import Alert from '../components/Alert'
import AppShell from '../components/AppShell'
import Badge from '../components/Badge'
import Button from '../components/Button'
import ConfirmDialog from '../components/ConfirmDialog'
import ItemCard, { ItemGrid } from '../components/ItemCard'
import ListToolbar, { FilterSelect, ListCount, SearchBox } from '../components/ListToolbar'
import Panel, { PageHead } from '../components/Panel'
import { formatDate, matchesWords, SESSION_STATUS } from '../labels'
import GroupFormDialog from './GroupFormDialog'
import GroupMembersDialog from './GroupMembersDialog'

export default function Groups({ user, onLogout }) {
  const { data, error, reload } = useApi(fetchAllGroups)
  const [query, setQuery] = useState('')
  const [session, setSession] = useState([])
  // null, { mode: 'create' }, { mode: 'edit', group } ou { mode: 'delete', group }
  const [dialog, setDialog] = useState(null)
  const canEdit = user.role !== 'accountant_reader'
  const multiOrg = user.role !== 'delegate_user'
  const closeAndReload = () => {
    setDialog(null)
    reload()
  }

  const groups = (data ?? []).filter(
    (g) =>
      (!session.length || session.includes(g.session_id)) &&
      matchesWords(query, g.name, g.session),
  )
  const sessions = [...new Map((data ?? []).map((g) => [g.session_id, g.session])).entries()].map(([value, label]) => ({
    value,
    label,
  }))

  return (
    <AppShell user={user} current="groups" onLogout={onLogout}>
      <PageHead
        title="Groupes"
        subtitle={
          user.organization
            ? `Classes et équipes de vos sessions — ${user.organization}`
            : 'Classes et équipes des sessions de toutes les structures'
        }
      />
      {error ? (
        <Alert>Impossible de charger les groupes</Alert>
      ) : (
        <Panel>
          <ListToolbar
            actions={
              <>
                <FilterSelect label="Session" value={session} onChange={setSession} options={sessions} />
                {canEdit && (
                  <Button icon="plus" onClick={() => setDialog({ mode: 'create' })}>
                    Nouveau groupe
                  </Button>
                )}
              </>
            }
          >
            <SearchBox label="Rechercher un groupe" value={query} onChange={setQuery} />
          </ListToolbar>

          <ItemGrid empty={data ? 'Aucun groupe' : 'Chargement…'}>
            {groups.map((g) => (
              <ItemCard
                key={g.id}
                title={g.name}
                sub={[
                  `${g.session} · ${formatDate(g.session_date)}`,
                  `${g.participants} participant${g.participants > 1 ? 's' : ''}`,
                  multiOrg && g.organization,
                ]
                  .filter(Boolean)
                  .join(' · ')}
                status={<Badge tone={SESSION_STATUS[g.session_status]?.tone}>{SESSION_STATUS[g.session_status]?.label ?? g.session_status}</Badge>}
                actions={
                  canEdit &&
                  g.session_status !== 'closed' && (
                    <>
                      <Button
                        variant="ghost"
                        icon="userPlus"
                        aria-label={`Gérer les membres du groupe ${g.name}`}
                        onClick={() => setDialog({ mode: 'members', group: g })}
                      />
                      <Button
                        variant="ghost"
                        icon="edit"
                        aria-label={`Renommer le groupe ${g.name}`}
                        onClick={() => setDialog({ mode: 'edit', group: g })}
                      />
                      <Button
                        variant="ghost"
                        icon="trash"
                        aria-label={`Supprimer le groupe ${g.name}`}
                        onClick={() => setDialog({ mode: 'delete', group: g })}
                      />
                    </>
                  )
                }
              />
            ))}
          </ItemGrid>
          {data && <ListCount count={groups.length} singular="groupe" plural="groupes" />}
        </Panel>
      )}
      {(dialog?.mode === 'create' || dialog?.mode === 'edit') && (
        <GroupFormDialog group={dialog.group} onClose={() => setDialog(null)} onSaved={closeAndReload} />
      )}
      {dialog?.mode === 'members' && (
        <GroupMembersDialog group={dialog.group} onClose={() => setDialog(null)} onSaved={closeAndReload} />
      )}
      {dialog?.mode === 'delete' && (
        <ConfirmDialog
          title="Supprimer le groupe"
          onConfirm={() => deleteGroup(dialog.group.id)}
          onClose={() => setDialog(null)}
          onDone={closeAndReload}
        >
          Supprimer le groupe « {dialog.group.name} » ?
          {dialog.group.participants > 0 &&
            ` Ses ${dialog.group.participants} participant${dialog.group.participants > 1 ? 's restent' : ' reste'} dans la session, sans groupe.`}
        </ConfirmDialog>
      )}
    </AppShell>
  )
}
