import { lazy, Suspense, useEffect, useState } from 'react'
import { currentUser, logout } from './api/auth'
import { useRoute } from './router'

// Chaque page est un chunk séparé : l'écran de connexion ne télécharge
// pas le code du tableau de bord, et inversement.
const Login = lazy(() => import('./pages/Login'))
const Dashboard = lazy(() => import('./pages/Dashboard'))
const Sessions = lazy(() => import('./pages/Sessions'))
const Participants = lazy(() => import('./pages/Participants'))
const Tests = lazy(() => import('./pages/Tests'))
const TestDetail = lazy(() => import('./pages/TestDetail'))

// Pages réservées à certains rôles (le backend refuse de toute façon les
// données ; ici on évite d'afficher une page vide).
const PAGE_ROLES = {
  sessions: ['league_admin', 'delegate_user', 'accountant_reader'],
  participants: ['league_admin', 'delegate_user', 'accountant_reader'],
  tests: ['league_admin', 'delegate_user'],
}

function Page({ path, ...props }) {
  const [page, id, tab] = path
  if (!PAGE_ROLES[page]?.includes(props.user.role)) return <Dashboard {...props} />
  if (page === 'sessions') return <Sessions {...props} />
  if (page === 'participants') return <Participants {...props} />
  return id ? <TestDetail {...props} id={id} tab={tab} /> : <Tests {...props} />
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

  async function handleLogout() {
    try {
      await logout()
    } finally {
      setUser(null)
      window.location.hash = ''
    }
  }

  if (user === undefined) return null

  return (
    <Suspense fallback={null}>
      {user ? <Page path={path} user={user} onLogout={handleLogout} /> : <Login onLoggedIn={setUser} />}
    </Suspense>
  )
}
