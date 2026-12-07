import { lazy, Suspense, useEffect, useState } from 'react'
import { currentUser, logout } from './api/auth'
import { startAutoFlush } from './api/outbox'
import { sendQueuedResult } from './api/sessions'
import { useRoute } from './router'

// Chaque page est un chunk séparé : l'écran de connexion ne télécharge
// pas le code du tableau de bord, et inversement.
const Login = lazy(() => import('./pages/Login'))
const Dashboard = lazy(() => import('./pages/Dashboard'))
const Sessions = lazy(() => import('./pages/Sessions'))
const SessionEntry = lazy(() => import('./pages/SessionEntry'))
const SessionDetail = lazy(() => import('./pages/SessionDetail'))
const Groups = lazy(() => import('./pages/Groups'))
const Participants = lazy(() => import('./pages/Participants'))
const Tests = lazy(() => import('./pages/Tests'))
const TestDetail = lazy(() => import('./pages/TestDetail'))
const Settings = lazy(() => import('./pages/Settings'))
const About = lazy(() => import('./pages/About'))
const Contact = lazy(() => import('./pages/Contact'))
const Progress = lazy(() => import('./pages/Progress'))
const ParticipantAccess = lazy(() => import('./pages/ParticipantAccess'))
// Bandeau du build démo uniquement (absent des autres builds).
const DemoBanner = import.meta.env.VITE_DEMO ? lazy(() => import('./demo/DemoBanner')) : null

// Pages réservées à certains rôles (le backend refuse de toute façon les
// données ; ici on évite d'afficher une page vide).
const PAGE_ROLES = {
  sessions: ['league_admin', 'delegate_user', 'accountant_reader'],
  groups: ['league_admin', 'delegate_user', 'accountant_reader'],
  participants: ['league_admin', 'delegate_user', 'accountant_reader'],
  tests: ['league_admin', 'delegate_user'],
  settings: ['league_admin', 'delegate_user', 'accountant_reader'],
  about: ['league_admin', 'delegate_user', 'accountant_reader'],
  contact: ['league_admin', 'delegate_user', 'accountant_reader'],
}

function Page({ path, ...props }) {
  const [page, id, tab] = path
  if (!PAGE_ROLES[page]?.includes(props.user.role)) return <Dashboard {...props} />
  if (page === 'sessions') {
    if (id && tab === 'saisie') return <SessionEntry {...props} id={id} />
    if (id && id !== 'new') return <SessionDetail {...props} id={id} tab={tab} />
    return <Sessions {...props} startCreating={id === 'new'} />
  }
  if (page === 'groups') return <Groups {...props} />
  if (page === 'participants') return <Participants {...props} startCreating={id === 'new'} />
  if (page === 'settings') return <Settings {...props} />
  if (page === 'about') return <About {...props} />
  if (page === 'contact') return <Contact {...props} />
  return id ? <TestDetail {...props} id={id} tab={tab} /> : <Tests {...props} />
}

const PAGE_TITLES = {
  sessions: 'Sessions', groups: 'Groupes', participants: 'Participants', tests: 'Tests & barèmes',
  settings: 'Paramètres', about: 'À propos', contact: 'Contact', progression: 'Progression', p: 'Fiche de résultats',
}

export default function App() {
  // undefined = session en cours de vérification, null = non connecté
  const [user, setUser] = useState(undefined)
  const path = useRoute()

  // Restaure la session au chargement : le jeton est dans un cookie
  // HttpOnly, seul le backend peut le lire, on lui demande donc qui on est.
  useEffect(() => {
    currentUser()
      .then(setUser)
      .catch(() => setUser(null))
  }, [])

  // Renvoie les résultats mis en attente hors connexion, une fois connecté.
  useEffect(() => (user ? startAutoFlush(sendQueuedResult) : undefined), [user])

  async function handleLogout() {
    try {
      await logout()
    } finally {
      setUser(null)
      window.location.hash = ''
    }
  }

  useEffect(() => {
    const name = PAGE_TITLES[path[0]]
    document.title = name ? `${name} — TESTAFORM` : 'TESTAFORM — BVAN'
  }, [path])

  if (user === undefined) return null
  if (!user && path[0] === 'progression') return <Suspense fallback={null}>{DemoBanner && <DemoBanner />}<Progress /></Suspense>

  // Lien personnel d'un participant : public, même connecté en staff.
  if (path[0] === 'p' && path[1]) return <Suspense fallback={null}><ParticipantAccess token={path[1]} /></Suspense>

  return (
    <Suspense fallback={null}>
      {DemoBanner && <DemoBanner loggedIn={!!user} />}
      {user ? <Page path={path} user={user} onLogout={handleLogout} /> : <Login onLoggedIn={setUser} />}
    </Suspense>
  )
}
