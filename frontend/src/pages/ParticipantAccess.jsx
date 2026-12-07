import { EXPORTS_AVAILABLE, fetchParticipantByToken, publicPdfUrl } from '../api/sessions'
import { useApi } from '../api/useApi'
import Alert from '../components/Alert'
import AppHeader from '../components/AppHeader'
import Icon from '../components/Icon'
import ParticipantHistory from './ParticipantHistory'
import ParticipantSheet from './ParticipantSheet'
import './Public.css'

// Page publique (#/p/<token>) : accueil du participant, sans compte.
export default function ParticipantAccess({ token }) {
  const { data, error } = useApi(() => fetchParticipantByToken(token), [token])

  return (
    <div className="login-page">
      <AppHeader />
      <main id="contenu" className="public-main">
        {error && <Alert>Lien invalide ou expiré.</Alert>}
        {data && (
          <>
            <h1 className="public-hello">Bonjour {data.first_name}</h1>
            <p className="public-sub">Ta fiche de résultats — {data.session}</p>
            {EXPORTS_AVAILABLE && (
              <p>
                <a className="btn btn--secondary" href={publicPdfUrl(token)} download>
                  <Icon name="download" />
                  Télécharger ma fiche (PDF)
                </a>
              </p>
            )}
            <ParticipantSheet token={token} />
            <ParticipantHistory token={token} />
          </>
        )}
      </main>
    </div>
  )
}
