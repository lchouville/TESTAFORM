import logoLigue from '../assets/images/logo-ligue.webp'
import './AppHeader.css'

// Évitement : le routage par hash interdit un vrai ancre #contenu.
function skipToContent(event) {
  event.preventDefault()
  const main = document.getElementById('contenu')
  main.tabIndex = -1
  main.focus()
}

// Bandeau haut commun à toutes les pages : TITRE à gauche, logo de la
// Ligue à droite. `start` accueille un élément avant le titre (burger).
export default function AppHeader({ start }) {
  return (
    <header className="app-header">
      <a className="skip-link" href="#contenu" onClick={skipToContent}>Aller au contenu</a>
      <div className="app-header__start">
        {start}
        <span className="app-header__title">TESTAFORM</span>
      </div>
      <span className="app-header__logo">
        <img src={logoLigue} alt="" width="32" height="32" />
        <span className="app-header__logo-label">Ligue de Normandie Athlétisme</span>
      </span>
    </header>
  )
}
