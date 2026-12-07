import { useState } from 'react'
import { deleteParticipant, EXPORTS_AVAILABLE, fetchParticipants, participantPdfUrl } from '../api/sessions'
import { useApi } from '../api/useApi'
import Alert from '../components/Alert'
import AppShell from '../components/AppShell'
import Button from '../components/Button'
import Icon from '../components/Icon'
import ConfirmDialog from '../components/ConfirmDialog'
import DownloadLinks from '../components/DownloadLinks'
import ItemCard, { ItemGrid } from '../components/ItemCard'
import ListToolbar, { FilterSelect, ListCount, SearchBox } from '../components/ListToolbar'
import Panel, { PageHead } from '../components/Panel'
import { AgeBadge, ParticipantStatus } from '../components/ParticipantBadges'
import { ageBandOptions, matchesWords, PARTICIPANT_STATUS } from '../labels'
import AccessLinkDialog from './AccessLinkDialog'
import ImportParticipantsDialog from './ImportParticipantsDialog'
import ParticipantFormDialog from './ParticipantFormDialog'

const STATUS_OPTIONS = Object.entries(PARTICIPANT_STATUS).map(([value, s]) => ({ value, label: s.label }))

// startCreating : ouvre directement le formulaire (raccourci #/participants/new).
export default function Participants({ user, onLogout, startCreating }) {
  const { data, error, reload } = useApi(fetchParticipants)
  const [query, setQuery] = useState('')
  const [status, setStatus] = useState([])
  const [ageBand, setAgeBand] = useState([])
  const [group, setGroup] = useState([])
  // null, { mode: 'create' }, { mode: 'edit', participant } ou { mode: 'delete', participant }
  const [dialog, setDialog] = useState(startCreating ? { mode: 'create' } : null)
  const canEdit = user.role !== 'accountant_reader'
  const closeAndReload = () => {
    setDialog(null)
    reload()
  }

  const participants = (data ?? []).filter(
    (p) =>
      (!status.length || status.includes(p.tested ? 'tested' : 'pending')) &&
      (!ageBand.length || ageBand.includes(p.age_band || 'none')) &&
      (!group.length || group.includes(p.group || 'none')) &&
      matchesWords(query, p.first_name, p.last_name, p.session, p.group),
  )
  // Les moins de 6 ans n'ont pas de tranche (age_band vide).
  const ageBands = ageBandOptions((data ?? []).map((p) => p.age_band).filter(Boolean))
  if (data?.some((p) => !p.age_band)) ageBands.unshift({ value: 'none', label: 'Moins de 6 ans' })

  // Groupes présents.
  const groups = [...new Set((data ?? []).map((p) => p.group).filter(Boolean))]
    .sort((a, b) => a.localeCompare(b, 'fr'))
    .map((name) => ({ value: name, label: name }))
  if (data?.some((p) => !p.group)) groups.unshift({ value: 'none', label: 'Sans groupe' })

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
                <FilterSelect label="Âge" value={ageBand} onChange={setAgeBand} options={ageBands} />
                <FilterSelect label="Groupe" value={group} onChange={setGroup} options={groups} />
                {canEdit && <DownloadLinks kind="participants" noun="les participants" />}
                {canEdit && (
                  <Button variant="secondary" icon="upload" onClick={() => setDialog({ mode: 'import' })}>
                    Importer
                  </Button>
                )}
                {canEdit && (
                  <Button icon="plus" onClick={() => setDialog({ mode: 'create' })}>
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
                sub={[p.session_count > 0 ? `${p.session_count} session${p.session_count > 1 ? 's' : ''}` : 'Aucune session', p.group].filter(Boolean).join(' · ')}
                status={<ParticipantStatus tested={p.tested} />}
                actions={
                  canEdit && (
                    <>
                      <Button
                        variant="secondary"
                        icon="link"
                        aria-label={`Lien d'accès de ${p.first_name} ${p.last_name}`}
                        onClick={() => setDialog({ mode: 'link', participant: p })}
                      >
                        Lien
                      </Button>
                      {EXPORTS_AVAILABLE && (
                        <a className="btn btn--secondary" href={participantPdfUrl(p.id)} download aria-label={`Fiche PDF de ${p.first_name} ${p.last_name}`}>
                          <Icon name="download" />
                          PDF
                        </a>
                      )}
                          <Button
                            variant="secondary"
                            icon="edit"
                            aria-label={`Modifier ${p.first_name} ${p.last_name}`}
                            onClick={() => setDialog({ mode: 'edit', participant: p })}
                          >
                            Modifier
                          </Button>
                          <Button
                            variant="ghost"
                            icon="trash"
                            aria-label={`Supprimer ${p.first_name} ${p.last_name}`}
                            onClick={() => setDialog({ mode: 'delete', participant: p })}
                          />
                    </>
                  )
                }
              />
            ))}
          </ItemGrid>
          {data && <ListCount count={participants.length} singular="participant" plural="participants" />}
        </Panel>
      )}
      {(dialog?.mode === 'create' || dialog?.mode === 'edit') && (
        <ParticipantFormDialog
          participantId={dialog.participant?.id}
          onClose={() => setDialog(null)}
          onSaved={closeAndReload}
        />
      )}
      {dialog?.mode === 'link' && <AccessLinkDialog participant={dialog.participant} onClose={() => setDialog(null)} />}
      {dialog?.mode === 'import' && <ImportParticipantsDialog onClose={() => setDialog(null)} onDone={closeAndReload} />}
      {dialog?.mode === 'delete' && (
        <ConfirmDialog
          title="Supprimer le participant"
          onConfirm={() => deleteParticipant(dialog.participant.id)}
          onClose={() => setDialog(null)}
          onDone={closeAndReload}
        >
          Supprimer définitivement {dialog.participant.first_name} {dialog.participant.last_name}
          {dialog.participant.tested && ' ainsi que ses résultats'} ? Cette action est irréversible.
        </ConfirmDialog>
      )}
    </AppShell>
  )
}
