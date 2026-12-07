import { useState } from 'react'
import { resetOutbox } from '../api/outbox'
import { DEMO_ROLES, demoRole, resetDemoData } from './demoApi'
import { roleLabel } from '../roles'
import './DemoBanner.css'

// Bandeau du build démo : explique que rien n'est envoyé, permet de changer de
// rôle, de simuler une coupure réseau (pour voir le tampon local) et de repartir de zéro.
export default function DemoBanner({ loggedIn }) {
  const [offline, setOffline] = useState(() => !!sessionStorage.getItem('demo-offline'))

  function toggleOffline(e) {
    setOffline(e.target.checked)
    if (e.target.checked) sessionStorage.setItem('demo-offline', '1')
    else {
      sessionStorage.removeItem('demo-offline')
      window.dispatchEvent(new Event('online')) // relance l'envoi des saisies en attente
    }
  }

  function reset() {
    resetDemoData()
    resetOutbox()
    sessionStorage.removeItem('demo-offline')
    window.location.reload()
  }

  function changeRole(e) {
    sessionStorage.setItem('demo-role', e.target.value)
    window.location.hash = ''
    window.location.reload()
  }

  return (
    <div className="demo-banner" role="region" aria-label="Mode démonstration">
      <span>Démonstration : les saisies de résultats restent dans votre navigateur, rien n’est envoyé.</span>
      {loggedIn ? (
        <>
        <label>
          <input type="checkbox" checked={offline} onChange={toggleOffline} /> Simuler une coupure réseau
        </label>
        <button type="button" onClick={reset}>Réinitialiser la démo</button>
        <label>
          Voir l’application en tant que{' '}
          <select value={demoRole()} onChange={changeRole}>
            {DEMO_ROLES.map((r) => <option key={r} value={r}>{roleLabel(r)}</option>)}
          </select>
        </label>
        </>
      ) : (
        <span>Connexion : <b>test</b> / <b>test</b></span>
      )}
    </div>
  )
}
