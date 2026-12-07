import { fetchProgress } from '../api/dashboard'
import { useApi } from '../api/useApi'
import Alert from '../components/Alert'
import AppHeader from '../components/AppHeader'
import StatCard, { StatGrid } from '../components/StatCard'
import { href } from '../router'
import './Public.css'

// Page publique (#/progression) : totaux uniquement, aucune donnée nominative.
export default function Progress() {
  const { data, error } = useApi(fetchProgress)

  return (
    <div className="login-page">
      <AppHeader />
      <main id="contenu" className="public-main">
        <h1 className="public-hello">Progression</h1>
        <p className="public-sub">TESTAFORM® — avancement en temps réel</p>
        {error && <Alert>Chiffres indisponibles pour le moment.</Alert>}
        {data && (
          <StatGrid>
            <StatCard label="Sessions" value={data.sessions} icon="calendar" tone="navy" />
            <StatCard label="Participants inscrits" value={data.participants} icon="users" tone="blue" />
            <StatCard label="Participants testés" value={data.tested_participants} icon="check" />
          </StatGrid>
        )}
        <p>
          <a className="public-link" href={href()}>Se connecter</a>
        </p>
      </main>
    </div>
  )
}
