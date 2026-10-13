import { lazy, Suspense, useEffect, useState } from 'react'
import { currentUser, logout } from './api/auth'

// Chaque page est un chunk séparé : l'écran de connexion ne télécharge
// pas le code du tableau de bord, et inversement.
const Login = lazy(() => import('./pages/Login'))
const Dashboard = lazy(() => import('./pages/Dashboard'))

export default function App() {
  // undefined = session en cours de vérification, null = non connecté
  const [user, setUser] = useState(undefined)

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
    }
  }

  if (user === undefined) return null

  return (
    <Suspense fallback={null}>
      {user ? <Dashboard user={user} onLogout={handleLogout} /> : <Login onLoggedIn={setUser} />}
    </Suspense>
  )
}
