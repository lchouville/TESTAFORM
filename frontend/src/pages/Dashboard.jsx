import { useEffect, useState } from 'react'
import { fetchDashboard } from '../api/dashboard'
import Alert from '../components/Alert'
import AppShell from '../components/AppShell'
import Badge from '../components/Badge'
import DataTable, { CellTitle } from '../components/DataTable'
import Panel, { PageHead } from '../components/Panel'
import StatCard, { StatGrid } from '../components/StatCard'
import { ROLES } from '../roles'

const USER_COLUMNS = [
  { key: 'name', label: 'Nom', render: (u) => <CellTitle title={`${u.first_name} ${u.last_name}`} sub={u.email} /> },
  { key: 'role', label: 'Rôle', render: (u) => <Badge tone={ROLES[u.role]?.tone}>{ROLES[u.role]?.label ?? u.role}</Badge> },
  {
    key: 'status',
    label: 'Statut',
    render: (u) => (u.is_active ? <Badge tone="navy">Actif</Badge> : <Badge>Inactif</Badge>),
  },
]

// Page d'accueil après connexion. Les données (une seule requête, au
// chargement) ne concernent que l'admin Ligue pour l'instant ; les autres
// rôles auront leur tableau de bord avec leurs propres modules.
export default function Dashboard({ user, onLogout }) {
  const isAdmin = user.role === 'league_admin'

  return (
    <AppShell user={user} current="dashboard" onLogout={onLogout}>
      <PageHead
        title="Tableau de bord"
        subtitle={`Bonjour ${user.first_name} — vue d'ensemble de la plateforme TESTAFORM® BVAN, Normandie Athlétisme`}
      />
      {isAdmin ? (
        <AdminOverview />
      ) : (
        <Panel title="Bienvenue">
          <p className="panel__body">Les modules de votre espace arrivent bientôt.</p>
        </Panel>
      )}
    </AppShell>
  )
}

function AdminOverview() {
  const [data, setData] = useState(null)
  const [error, setError] = useState(null)

  useEffect(() => {
    let cancelled = false
    fetchDashboard()
      .then((d) => !cancelled && setData(d))
      .catch(() => !cancelled && setError('Impossible de charger le tableau de bord'))
    return () => {
      cancelled = true
    }
  }, [])

  if (error) return <Alert>{error}</Alert>

  return (
    <>
      <StatGrid>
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
