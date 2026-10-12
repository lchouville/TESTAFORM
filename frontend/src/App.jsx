import { useState } from 'react'
import Login from './pages/Login'

export default function App() {
  const [user, setUser] = useState(null)

  if (!user) {
    return <Login onLoggedIn={setUser} />
  }

  // Placeholder post-login screen — the real dashboard (per role) will
  // replace this as the rest of the app is built.
  return (
    <main style={{ padding: 32, fontFamily: 'Inter, sans-serif' }}>
      <h1>Bienvenue, {user.first_name} {user.last_name}</h1>
      <p>Rôle : {user.role}</p>
    </main>
  )
}
