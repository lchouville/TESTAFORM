import { useState } from 'react'
import { deleteGroup, deleteParticipant, fetchGroups, fetchParticipants, fetchSession } from '../api/sessions'
import { fetchTests } from '../api/tests'
import { useApi } from '../api/useApi'
import Alert from '../components/Alert'
import AppShell from '../components/AppShell'
import Badge from '../components/Badge'
import Button from '../components/Button'
import ConfirmDialog from '../components/ConfirmDialog'
import Icon from '../components/Icon'
import ItemCard, { ItemGrid } from '../components/ItemCard'
import ListToolbar, { ListCount, SearchBox } from '../components/ListToolbar'
import PageTabs from '../components/PageTabs'
import Panel, { PageHead } from '../components/Panel'
import { AgeBadge, ParticipantStatus } from '../components/ParticipantBadges'
import { formatDate, matchesWords, SESSION_CATEGORY, SESSION_STATUS, unitLabel } from '../labels'
import { href } from '../router'
import AccessLinkDialog from './AccessLinkDialog'
import GroupFormDialog from './GroupFormDialog'
import GroupMembersDialog from './GroupMembersDialog'
import ImportParticipantsDialog from './ImportParticipantsDialog'
import ParticipantFormDialog from './ParticipantFormDialog'
import SessionFormDialog from './SessionFormDialog'
import './TestDetail.css' // .back-link, partagé avec la fiche d'un test

// Page d'une session (#/sessions/<id>, /groupes, /tests) : tout ce qui
// concerne une session au même endroit, sans re-choisir la session dans
// chaque formulaire. Une session terminée est en lecture seule.
export default function SessionDetail({ user, onLogout, id, tab = 'participants' }) {
  const { data: session, error, reload: reloadSession } = useApi(() => fetchSession(id), [id])
  const { data: allParticipants, reload: reloadParticipants } = useApi(fetchParticipants)
  const { data: groups, reload: reloadGroups } = useApi(() => fetchGroups(id), [id])
  const { data: tests } = useApi(() => fetchTests().catch(() => []))
  const [query, setQuery] = useState('')
  const [dialog, setDialog] = useState(null)

  const locked = session?.status === 'closed'
  const canEdit = user.role !== 'accountant_reader' && !locked
  const participants = (allParticipants ?? []).filter(
    (p) => p.session_id === id && matchesWords(query, p.first_name, p.last_name, p.group),
  )
  const chosenTests = (tests ?? []).filter((t) => session?.test_ids?.includes(t.id))
  const done = () => {
    setDialog(null)
    reloadSession()
    reloadParticipants()
    reloadGroups()
  }

  const tabs = [
    { id: 'participants', label: 'Participants', href: href('sessions', id) },
    { id: 'groupes', label: 'Groupes', href: href('sessions', id, 'groupes') },
    { id: 'tests', label: 'Tests', href: href('sessions', id, 'tests') },
  ]

  return (
    <AppShell user={user} current="sessions" onLogout={onLogout}>
      <a className="back-link" href={href('sessions')}>
        <Icon name="chevronLeft" />
        Toutes les sessions
      </a>
      {error && <Alert>Session introuvable.</Alert>}
      {session && (
        <>
          <PageHead
            title={session.name}
            subtitle={[formatDate(session.date), session.location, SESSION_CATEGORY[session.category]].filter(Boolean).join(' · ')}
            actions={
              <>
                <Badge tone={SESSION_STATUS[session.status]?.tone}>{SESSION_STATUS[session.status]?.label ?? session.status}</Badge>
                {canEdit && (
                  <>
                    <a className="btn btn--primary" href={href('sessions', id, 'saisie')}>
                      <Icon name="clipboard" />
                      Saisir les résultats
                    </a>
                    <Button variant="secondary" icon="edit" onClick={() => setDialog({ mode: 'session' })}>
                      Modifier
                    </Button>
                  </>
                )}
              </>
            }
          />
          {locked && <Alert tone="warning">Cette session est terminée : elle n’est plus modifiable.</Alert>}
          <PageTabs tabs={tabs} current={tab} />

          {tab === 'participants' && (
            <Panel>
              <ListToolbar
                actions={
                  canEdit && (
                    <>
                      <Button variant="secondary" icon="upload" onClick={() => setDialog({ mode: 'import' })}>
                        Importer
                      </Button>
                      <Button icon="plus" onClick={() => setDialog({ mode: 'participant' })}>
                        Ajouter
                      </Button>
                    </>
                  )
                }
              >
                <SearchBox label="Rechercher un participant" value={query} onChange={setQuery} />
              </ListToolbar>
              <ItemGrid empty={allParticipants ? 'Aucun participant dans cette session' : 'Chargement…'}>
                {participants.map((p) => (
                  <ItemCard
                    key={p.id}
                    title={`${p.first_name} ${p.last_name}`}
                    tag={<AgeBadge participant={p} />}
                    sub={p.group}
                    status={<ParticipantStatus tested={p.tested} />}
                    actions={
                      user.role !== 'accountant_reader' && (
                        <>
                          <Button variant="secondary" icon="link" aria-label={`Lien d'accès de ${p.first_name} ${p.last_name}`} onClick={() => setDialog({ mode: 'link', participant: p })}>
                            Lien
                          </Button>
                          {canEdit && (
                            <>
                              <Button variant="secondary" icon="edit" aria-label={`Modifier ${p.first_name} ${p.last_name}`} onClick={() => setDialog({ mode: 'participant', participant: p })}>
                                Modifier
                              </Button>
                              <Button variant="ghost" icon="trash" aria-label={`Supprimer ${p.first_name} ${p.last_name}`} onClick={() => setDialog({ mode: 'delete-participant', participant: p })} />
                            </>
                          )}
                        </>
                      )
                    }
                  />
                ))}
              </ItemGrid>
              {allParticipants && <ListCount count={participants.length} singular="participant" plural="participants" />}
            </Panel>
          )}

          {tab === 'groupes' && (
            <Panel>
              <ListToolbar actions={canEdit && <Button icon="plus" onClick={() => setDialog({ mode: 'group' })}>Nouveau groupe</Button>}>
                <span className="panel__title">Classes et équipes de la session</span>
              </ListToolbar>
              <ItemGrid empty={groups ? 'Aucun groupe' : 'Chargement…'}>
                {(groups ?? []).map((g) => (
                  <ItemCard
                    key={g.id}
                    title={g.name}
                    sub={`${g.participants} participant${g.participants > 1 ? 's' : ''}`}
                    actions={
                      canEdit && (
                        <>
                          <Button variant="secondary" icon="userPlus" aria-label={`Gérer les membres du groupe ${g.name}`} onClick={() => setDialog({ mode: 'members', group: g })}>
                            Membres
                          </Button>
                          <Button variant="secondary" icon="edit" aria-label={`Renommer le groupe ${g.name}`} onClick={() => setDialog({ mode: 'group', group: g })}>
                            Renommer
                          </Button>
                          <Button variant="ghost" icon="trash" aria-label={`Supprimer le groupe ${g.name}`} onClick={() => setDialog({ mode: 'delete-group', group: g })} />
                        </>
                      )
                    }
                  />
                ))}
              </ItemGrid>
            </Panel>
          )}

          {tab === 'tests' && (
            <Panel>
              <ItemGrid empty={tests ? 'Aucun test choisi pour cette session' : 'Chargement…'}>
                {chosenTests.map((t) => (
                  <ItemCard key={t.id} title={t.name} sub={`${t.quality} · ${unitLabel(t.unit)}`} />
                ))}
              </ItemGrid>
              {canEdit && (
                <p className="panel__body">
                  Pour changer les tests proposés, utilisez « Modifier » en haut de la page.
                </p>
              )}
            </Panel>
          )}
        </>
      )}

      {dialog?.mode === 'session' && <SessionFormDialog user={user} sessionId={id} onClose={() => setDialog(null)} onSaved={done} />}
      {dialog?.mode === 'participant' && (
        <ParticipantFormDialog participantId={dialog.participant?.id} presetSessionId={id} onClose={() => setDialog(null)} onSaved={done} />
      )}
      {dialog?.mode === 'import' && <ImportParticipantsDialog presetSessionId={id} onClose={() => setDialog(null)} onDone={done} />}
      {dialog?.mode === 'link' && <AccessLinkDialog participant={dialog.participant} onClose={() => setDialog(null)} />}
      {dialog?.mode === 'group' && <GroupFormDialog group={dialog.group} presetSessionId={id} onClose={() => setDialog(null)} onSaved={done} />}
      {dialog?.mode === 'members' && <GroupMembersDialog group={dialog.group} onClose={() => setDialog(null)} onSaved={done} />}
      {dialog?.mode === 'delete-participant' && (
        <ConfirmDialog title="Supprimer le participant" onConfirm={() => deleteParticipant(dialog.participant.id)} onClose={() => setDialog(null)} onDone={done}>
          Supprimer définitivement {dialog.participant.first_name} {dialog.participant.last_name}
          {dialog.participant.tested && ' ainsi que ses résultats'} ? Cette action est irréversible.
        </ConfirmDialog>
      )}
      {dialog?.mode === 'delete-group' && (
        <ConfirmDialog title="Supprimer le groupe" onConfirm={() => deleteGroup(dialog.group.id)} onClose={() => setDialog(null)} onDone={done}>
          Supprimer le groupe {dialog.group.name} ? Ses participants restent dans la session, sans groupe.
        </ConfirmDialog>
      )}
    </AppShell>
  )
}
