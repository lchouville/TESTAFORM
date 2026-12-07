import { fetchDashboard } from '../api/dashboard'
import { useApi } from '../api/useApi'
import Alert from '../components/Alert'
import AppShell from '../components/AppShell'
import Badge from '../components/Badge'
import Icon from '../components/Icon'
import DataTable, { CellTitle } from '../components/DataTable'
import ItemCard, { ItemGrid } from '../components/ItemCard'
import Panel, { PageHead } from '../components/Panel'
import { AgeBadge, ParticipantStatus } from '../components/ParticipantBadges'
import StatCard, { StatGrid } from '../components/StatCard'
import { formatDate, SESSION_STATUS } from '../labels'
import { ROLES } from '../roles'
import { href } from '../router'

const USER_COLUMNS = [
  { key: 'name', label: 'Nom', render: (u) => <CellTitle title={`${u.first_name} ${u.last_name}`} sub={u.email} /> },
  { key: 'role', label: 'Rôle', render: (u) => <Badge tone={ROLES[u.role]?.tone}>{ROLES[u.role]?.label ?? u.role}</Badge> },
  {
    key: 'status',
    label: 'Statut',
    render: (u) => (u.is_active ? <Badge tone="navy">Actif</Badge> : <Badge>Inactif</Badge>),
  },
]

const SESSION_COLUMNS = [
  { key: 'name', label: 'Session', render: (s) => <CellTitle title={s.name} sub={formatDate(s.date)} /> },
  { key: 'participants', label: 'Participants' },
  {
    key: 'status',
    label: 'Statut',
    render: (s) => <Badge tone={SESSION_STATUS[s.status]?.tone}>{SESSION_STATUS[s.status]?.label ?? s.status}</Badge>,
  },
]

function SeeAll({ to }) {
  return (
    <a className="see-all" href={href(to)}>
      voir tout
    </a>
  )
}

// Page d'accueil après connexion : chiffres de toute la plateforme pour
// l'admin Ligue, ceux de sa structure pour le délégué.
export default function Dashboard({ user, onLogout }) {
  const subtitle =
    user.role === 'delegate_user'
      ? `Bienvenue ${user.first_name} — voici l'activité de votre club sur la plateforme TESTAFORM® BVAN`
      : `Bonjour ${user.first_name} — vue d'ensemble de la plateforme TESTAFORM® BVAN, Normandie Athlétisme`

  return (
    <AppShell user={user} current="dashboard" onLogout={onLogout}>
      <PageHead title="Tableau de bord" subtitle={subtitle} />
      {user.role === 'league_admin' && <AdminOverview />}
      {user.role === 'delegate_user' && <DelegateOverview />}
      {user.role !== 'league_admin' && user.role !== 'delegate_user' && (
        <Panel title="Bienvenue">
          <p className="panel__body">Les modules de votre espace arrivent bientôt.</p>
        </Panel>
      )}
    </AppShell>
  )
}

function AdminOverview() {
  const { data, error } = useApi(fetchDashboard)
  if (error) return <Alert>Impossible de charger le tableau de bord</Alert>

  return (
    <>
      <StatGrid>
        <StatCard value={data?.active_sessions ?? '…'} label="Sessions actives" icon="calendar" tone="red" />
        <StatCard value={data?.tested_participants ?? '…'} label="Participants testés" icon="users" tone="navy" />
        <StatCard value={data?.delegates ?? '…'} label="Utilisateurs délégués" icon="check" tone="blue" />
        <StatCard value={data?.organizations ?? '…'} label="Clubs partenaires" icon="building" tone="gold" />
      </StatGrid>

      <Panel title="Utilisateurs">
        <DataTable
          columns={USER_COLUMNS}
          rows={data?.users ?? []}
          rowKey={(u) => u.email}
          empty={data ? 'Aucun utilisateur' : 'Chargement…'}
        />
      </Panel>
    </>
  )
}

function DelegateOverview() {
  const { data, error } = useApi(fetchDashboard)
  if (error) return <Alert>Impossible de charger le tableau de bord</Alert>
  // Raccourci vers la saisie de la première session en cours (s'il y en a une).
  const inProgress = (data?.recent_sessions ?? []).find((s) => s.status === 'in_progress')

  return (
    <>
      <StatGrid>
        <StatCard value={data?.sessions ?? '…'} label="Sessions" icon="calendar" tone="red" />
        <StatCard value={data?.participants ?? '…'} label="Participants" icon="users" tone="navy" />
        <StatCard value={data?.pending_tests ?? '…'} label="En attente de test" icon="clock" tone="gold" />
      </StatGrid>

      <Panel title="Actions rapides">
        <div className="quick-actions">
          <a className="btn btn--primary" href={href('sessions', 'new')}>
            <Icon name="plus" />
            Nouvelle session
          </a>
          <a className="btn btn--secondary" href={href('participants', 'new')}>
            <Icon name="userPlus" />
            Ajouter un participant
          </a>
          {inProgress && (
            <a className="btn btn--secondary" href={href('sessions', inProgress.id, 'saisie')}>
              <Icon name="clipboard" />
              Saisir les résultats : {inProgress.name}
            </a>
          )}
        </div>
      </Panel>

      <Panel title="Sessions récentes" actions={<SeeAll to="sessions" />}>
        <DataTable
          columns={SESSION_COLUMNS}
          rows={data?.recent_sessions ?? []}
          rowKey={(s) => s.id}
          empty={data ? 'Aucune session' : 'Chargement…'}
        />
      </Panel>

      <Panel title="Derniers participants" actions={<SeeAll to="participants" />}>
        <ItemGrid empty={data ? 'Aucun participant' : 'Chargement…'}>
          {(data?.recent_participants ?? []).map((p) => (
            <ItemCard
              key={p.id}
              title={`${p.first_name} ${p.last_name}`}
              tag={p.age_label && <AgeBadge participant={p} />}
              sub={p.session}
              status={<ParticipantStatus tested={p.tested} />}
            />
          ))}
        </ItemGrid>
      </Panel>
    </>
  )
}
