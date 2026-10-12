import { useState } from 'react'
import { login, AuthError } from '../api/auth'
import backgroundLight from '../assets/images/background-light.png'
import logoLigue from '../assets/images/logo-ligue.jpeg'
import './Login.css'

export default function Login({ onLoggedIn }) {
  const [email, setEmail] = useState('')
  const [password, setPassword] = useState('')
  const [showPassword, setShowPassword] = useState(false)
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
      setError(err instanceof AuthError ? err.message : 'Connexion impossible pour le moment')
    } finally {
      setLoading(false)
    }
  }

  return (
    <div className="login-page">
      <div
        className="bg-scene"
        style={{ backgroundImage: `url(${backgroundLight})` }}
        aria-hidden="true"
      />

      <header className="login-header">
        <span className="titre">TESTAFORM</span>
        <span className="logo">
          <img src={logoLigue} alt="Logo de la Ligue de Normandie Athlétisme" />
          <span className="logo-label">Ligue de Normandie Athlétisme</span>
        </span>
      </header>

      <main id="contenu" className="login-main">
        <div className="hero-card">
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" aria-hidden="true">
            <circle cx="12" cy="12" r="10" />
            <polyline points="12 6 12 12 16 14" />
          </svg>
          <p>
            <b>Chaque test, chaque progrès, mesurés comme sur la piste.</b>
            <span>
              TESTAFORM® BVAN accompagne les clubs et licenciés de Normandie Athlétisme dans le
              suivi de leurs performances.
            </span>
          </p>
        </div>

        <div className="panel">
          <div className="card-shadow">
            <form className="card" onSubmit={handleSubmit} noValidate>
              <div className="brand">
                <div className="brand-icon" aria-hidden="true">
                  <svg viewBox="0 0 24 24" fill="none" stroke="#fff" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
                    <circle cx="12" cy="12" r="10" />
                    <polyline points="12 6 12 12 16 14" />
                  </svg>
                </div>
                <div className="brand-eyebrow">
                  TESTAFORM<sup>®</sup> BVAN <b>BY NORMANDIE ATHLÉTISME</b>
                </div>
                <h1 className="page-title">Connexion</h1>
                <div className="brand-sub">Accédez à votre espace TESTAFORM®</div>
              </div>

              {error && (
                <div className="form-error" role="alert">
                  {error}
                </div>
              )}

              <div className="field">
                <label htmlFor="email">E-mail</label>
                <div className="input-wrap">
                  <svg className="leading-icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" aria-hidden="true">
                    <rect x="2" y="4" width="20" height="16" rx="2" />
                    <path d="M2 7l10 6 10-6" />
                  </svg>
                  <input
                    type="email"
                    id="email"
                    name="email"
                    autoComplete="email"
                    placeholder="vous@exemple.com"
                    value={email}
                    onChange={(e) => setEmail(e.target.value)}
                    required
                  />
                </div>
              </div>

              <div className="field">
                <label htmlFor="pwd">Mot de passe</label>
                <div className="input-wrap">
                  <svg className="leading-icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" aria-hidden="true">
                    <rect x="4" y="10" width="16" height="10" rx="2" />
                    <path d="M8 10V7a4 4 0 0 1 8 0v3" />
                  </svg>
                  <input
                    type={showPassword ? 'text' : 'password'}
                    id="pwd"
                    name="pwd"
                    autoComplete="current-password"
                    placeholder="••••••••••"
                    value={password}
                    onChange={(e) => setPassword(e.target.value)}
                    required
                  />
                  <button
                    type="button"
                    className="toggle-pwd"
                    aria-pressed={showPassword}
                    aria-label={showPassword ? 'Masquer le mot de passe' : 'Afficher le mot de passe'}
                    onClick={() => setShowPassword((v) => !v)}
                  >
                    {showPassword ? (
                      <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" aria-hidden="true">
                        <path d="M17.94 17.94A10.94 10.94 0 0 1 12 19c-7 0-11-7-11-7a21.6 21.6 0 0 1 5.06-6.06M9.9 4.24A10.94 10.94 0 0 1 12 4c7 0 11 7 11 7a21.6 21.6 0 0 1-2.16 3.19m-6.72-1.07a3 3 0 1 1-4.24-4.24" />
                        <line x1="1" y1="1" x2="23" y2="23" />
                      </svg>
                    ) : (
                      <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" aria-hidden="true">
                        <path d="M1 12s4-7 11-7 11 7 11 7-4 7-11 7-11-7-11-7z" />
                        <circle cx="12" cy="12" r="3" />
                      </svg>
                    )}
                  </button>
                </div>
              </div>

              <button className="submit" type="submit" disabled={loading}>
                <svg viewBox="0 0 24 24" fill="none" stroke="#fff" strokeWidth="2.4" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
                  <polygon points="6 3 20 12 6 21 6 3" />
                </svg>
                {loading ? 'Connexion…' : 'Se connecter'}
              </button>
            </form>
          </div>
        </div>
      </main>
    </div>
  )
}
