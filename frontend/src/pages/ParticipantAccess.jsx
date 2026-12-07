import { fetchParticipantByToken } from '../api/sessions'
import { useApi } from '../api/useApi'
import Alert from '../components/Alert'
import AppHeader from '../components/AppHeader'
import { PageHead } from '../components/Panel'

// Page publique (#/p/<token>) : accueil du participant, sans compte.
export default function ParticipantAccess({ token }) {
  const { data, error } = useApi(() => fetchParticipantByToken(token), [token])

  return (
    <div className="login-page">
      <AppHeader />
      <main id="contenu" className="login-main">
        {error && <Alert>Lien invalide ou expiré.</Alert>}
        {data && (
          <>
            <PageHead title={`Bonjour ${data.first_name}`} subtitle={data.session} />
            {/* TODO merge : <ParticipantSheet token={token} /> (import './ParticipantSheet', agent « fiche résultats ») */}
          </>
        )}
      </main>
    </div>
  )
}
