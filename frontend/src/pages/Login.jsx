import { useState } from 'react'
import { login } from '../api/auth'
import { ApiError } from '../api/client'
import Alert from '../components/Alert'
import AppHeader from '../components/AppHeader'
import Backdrop from '../components/Backdrop'
import Button from '../components/Button'
import Icon from '../components/Icon'
import TextField, { PasswordField } from '../components/TextField'
import './Login.css'

export default function Login({ onLoggedIn }) {
  const [email, setEmail] = useState('')
  const [password, setPassword] = useState('')
  const [error, setError] = useState(null)
  const [loading, setLoading] = useState(false)

  async function handleSubmit(e) {
    e.preventDefault()
    setError(null)
    setLoading(true)
    try {
      const user = await login(email, password)
      onLoggedIn?.(user)
    } catch (err) {
      setError(err instanceof ApiError && err.status < 500 ? err.message : 'Connexion impossible pour le moment')
    } finally {
      setLoading(false)
    }
  }

  return (
    <div className="login-page">
      <Backdrop fixed />
      <AppHeader />

      <main id="contenu" className="login-main">
        <div className="hero-card">
          <Icon name="clock" />
          <p>
            <b>Chaque test, chaque progrès, mesurés comme sur la piste.</b>
            <span>
              TESTAFORM® BVAN accompagne les clubs et licenciés de Normandie Athlétisme dans le
              suivi de leurs performances.
            </span>
          </p>
        </div>

        <form className="login-card" onSubmit={handleSubmit} noValidate>
          <div className="brand">
            <div className="brand__icon">
              <Icon name="clock" />
            </div>
            <div className="brand__eyebrow">
              TESTAFORM<sup>®</sup> BVAN <b>BY NORMANDIE ATHLÉTISME</b>
            </div>
            <h1 className="brand__title">Connexion</h1>
            <div className="brand__sub">Accédez à votre espace TESTAFORM®</div>
          </div>

          {error && <Alert>{error}</Alert>}

          <TextField
            id="email"
            label="E-mail"
            icon="mail"
            type="email"
            autoComplete="email"
            placeholder="vous@exemple.com"
            value={email}
            onChange={(e) => setEmail(e.target.value)}
            required
          />
          <PasswordField
            id="pwd"
            label="Mot de passe"
            autoComplete="current-password"
            placeholder="••••••••••"
            value={password}
            onChange={(e) => setPassword(e.target.value)}
            required
          />

          <Button type="submit" variant="block" icon="play" disabled={loading}>
            {loading ? 'Connexion…' : 'Se connecter'}
          </Button>
        </form>
      </main>
    </div>
  )
}
