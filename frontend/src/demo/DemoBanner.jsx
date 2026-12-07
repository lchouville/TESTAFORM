import { DEMO_ROLES, demoRole } from './demoApi'
import { roleLabel } from '../roles'
import './DemoBanner.css'

// Bandeau du build démo : rappelle la lecture seule et permet de changer de rôle.
export default function DemoBanner({ loggedIn }) {
  function changeRole(e) {
    sessionStorage.setItem('demo-role', e.target.value)
    window.location.hash = ''
    window.location.reload()
  }

  return (
    <div className="demo-banner" role="region" aria-label="Mode démonstration">
      <span>Démonstration en lecture seule : aucune donnée n’est enregistrée.</span>
      {loggedIn ? (
        <label>
          Voir l’application en tant que{' '}
          <select value={demoRole()} onChange={changeRole}>
            {DEMO_ROLES.map((r) => <option key={r} value={r}>{roleLabel(r)}</option>)}
          </select>
        </label>
      ) : (
        <span>Connexion : <b>test</b> / <b>test</b></span>
      )}
    </div>
  )
}
