import { useState } from 'react'
import { useSiteSettings } from '../api/settings'
import { href } from '../router'
import { roleLabel } from '../roles'
import AppHeader from './AppHeader'
import Backdrop from './Backdrop'
import Button from './Button'
import Icon from './Icon'
import './AppShell.css'

// Menus des maquettes, par rôle. Les entrées dont la page n'existe pas
// encore sont affichées mais désactivées.
const MENUS = {
  league_admin: [
    { id: 'dashboard', label: 'Tableau de bord', icon: 'home' },
    { id: 'sessions', label: 'Sessions', icon: 'calendar' },
    { id: 'groups', label: 'Groupes', icon: 'users' },
    { id: 'participants', label: 'Participants', icon: 'userPlus' },
    { id: 'tests', label: 'Tests & barèmes', icon: 'clipboard' },
    { id: 'users', label: 'Utilisateurs', icon: 'users' },
    { id: 'roles', label: 'Rôles & permissions', icon: 'shield' },
    { id: 'clubs', label: 'Clubs', icon: 'building' },
    { id: 'settings', label: 'Paramètres', icon: 'settings' },
  ],
  delegate_user: [
    { id: 'dashboard', label: 'Tableau de bord', icon: 'home' },
    { id: 'sessions', label: 'Mes sessions', icon: 'calendar' },
    { id: 'groups', label: 'Groupes', icon: 'users' },
    { id: 'participants', label: 'Participants', icon: 'userPlus' },
    { id: 'tests', label: 'Tests & barèmes', icon: 'clipboard' },
    { id: 'import', label: 'Importer des participants', icon: 'upload' },
    { id: 'profile', label: 'Mon profil', icon: 'user' },
    { id: 'settings', label: 'Paramètres', icon: 'settings' },
  ],
  accountant_reader: [
    { id: 'dashboard', label: 'Tableau de bord', icon: 'home' },
    { id: 'sessions', label: 'Sessions', icon: 'calendar' },
    { id: 'groups', label: 'Groupes', icon: 'users' },
    { id: 'participants', label: 'Participants', icon: 'userPlus' },
    { id: 'settings', label: 'Paramètres', icon: 'settings' },
  ],
}
const DEFAULT_MENU = [{ id: 'dashboard', label: 'Tableau de bord', icon: 'home' }]
const AVAILABLE = new Set(['dashboard', 'sessions', 'groups', 'participants', 'tests', 'settings'])
const DEFAULT_MENTION = 'Plateforme réservée aux comptes autorisés par Normandie Athlétisme.'

function initials(user) {
  return `${user.first_name?.[0] ?? ''}${user.last_name?.[0] ?? ''}`.toUpperCase()
}

// Gabarit des pages connectées : header, menu latéral (repliable sur
// mobile), contenu sur fond décoré, pied de page.
export default function AppShell({ user, current = 'dashboard', onLogout, children }) {
  const [menuOpen, setMenuOpen] = useState(false)
  const menu = MENUS[user.role] ?? DEFAULT_MENU
  const site = useSiteSettings()

  return (
    <div className="shell">
      <AppHeader
        start={
          <Button
            variant="icon"
            className="shell__burger"
            icon={menuOpen ? 'close' : 'menu'}
            aria-label={menuOpen ? 'Fermer le menu' : 'Ouvrir le menu'}
            aria-controls="sidebar"
            aria-expanded={menuOpen}
            onClick={() => setMenuOpen((v) => !v)}
          />
        }
      />

      <div className="shell__layout">
        <aside id="sidebar" className={menuOpen ? 'sidebar is-open' : 'sidebar'}>
          <div className="sidebar__accent" />
          <div className="sidebar__label">Menu</div>
          <nav className="sidebar__menu" aria-label="Menu principal">
            {menu.map((item) =>
              AVAILABLE.has(item.id) ? (
                <a
                  key={item.id}
                  href={item.id === 'dashboard' ? '#/' : href(item.id)}
                  className={item.id === current ? 'is-active' : undefined}
                  aria-current={item.id === current ? 'page' : undefined}
                  onClick={() => setMenuOpen(false)}
                >
                  <Icon name={item.icon} />
                  {item.label}
                </a>
              ) : (
                <button key={item.id} type="button" disabled title="Bientôt disponible">
                  <Icon name={item.icon} />
                  {item.label}
                </button>
              ),
            )}
          </nav>

          <div className="sidebar__footer">
            <div className="profile">
              <div className="profile__avatar" aria-hidden="true">{initials(user)}</div>
              <div>
                <div className="profile__name">{user.first_name} {user.last_name}</div>
                <div className="profile__role">{roleLabel(user.role)}</div>
              </div>
            </div>
            <button type="button" className="sidebar__logout" onClick={onLogout}>
              <Icon name="logout" />
              Déconnexion
            </button>
          </div>
        </aside>

        <main id="contenu" className="shell__content">
          <Backdrop />
          {children}
        </main>
      </div>

      <footer className="shell__footer">
        <div className="shell__footer-accent" />
        <div className="shell__footer-inner">
          <span className="shell__footer-brand">TESTAFORM® BVAN</span>
          <nav className="shell__footer-links" aria-label="Informations">
            <a href={href('about')} aria-current={current === 'about' ? 'page' : undefined}>
              À propos
            </a>
            <a href={href('contact')} aria-current={current === 'contact' ? 'page' : undefined}>
              Contact
            </a>
          </nav>
          <span className="shell__footer-mention">
            {site ? site.footer_mention : DEFAULT_MENTION}
            {site?.contact_email && (
              <>
                {' '}
                Contact : <a href={`mailto:${site.contact_email}`}>{site.contact_email}</a>
              </>
            )}
          </span>
        </div>
      </footer>
    </div>
  )
}
